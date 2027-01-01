/**
 * A list is one tab stop (openspec refine-shell-and-tables, UX34, R10 to R13).
 *
 *   J5   Test runs flat and grouped, Test cases flat and tree, at 1440 and at
 *        390: Tab in, Tab out; down 40 times and End reach rows that were not
 *        mounted, the focus on them; back to the list, Tab enters at the row
 *        left (grouped, closed on return, at its group's head); on a group's
 *        head right opens and left closes; the head's filter verb is a stop on
 *        the current row alone
 *   J5a  Test runs grouped, at both tiers: the arrows reach "Show n more",
 *        "Show all n in this group" and Retry; Enter there, the answer held,
 *        waits on the group's head and lands on the first run it brought.
 *        Unassigned runs keeps its three stops a row
 *   J6   Ctrl+Enter on a run opens a new tab at 1440 and at 390; Space opens;
 *        left and right page an open test case from its pane, and do nothing
 *        on a row
 *   R6   (openspec fix-false-claims-rest, C8 to C10) a hidden run opens at its
 *        link's address, `?show=hidden` kept: Enter, Space and the row's press
 *        in the flat list at 1440, 820 and 390, the grouped narrow rows and the
 *        cards; a run that is not hidden, listed beside it, carries no `show`.
 *        With TOR_SHOTS_DIR the arrivals are shot before the cell asserts
 *
 *   J7   Defects flat and grouped, at both tiers: as J5 (the rows are all
 *        mounted: down 40 and End scroll to them); `x` and Shift+X select from
 *        the row and Tab passes no checkbox; `j` and `k` cross into a closed
 *        group and open it; Escape in the filter, then `j` at once, moves
 *        the walk (the bar's grace after a blur is no overlay); on a head
 *        right opens and left closes; the verb of
 *        a wide row is a stop on the current row alone
 *   J7a  a test run report's Defects tab: Tab in, the current row's checkbox,
 *        which Space checks, then out; the arrows, Home and End
 *   J8   axe on the Defects tree: no finding
 *
 * The world is this file's own project, seeded here once (idempotent): enough
 * runs and test cases that neither windowed list mounts them all, a verdict
 * group past the 50 rows one read brings, and runs with and without one
 * property. The defects stand in a second project: one run with three failed
 * results (one suggestion confirmed), enough defects written by hand that the
 * list is longer than the screen, in three states, and one mute. Both ids
 * sort after every other project's, so no other journey's rail moves. The
 * `lk keys pair` cell shoots the evidence pair on request, `lk defects pair`
 * the Defects one.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { test, expect, appReady, filterAtRest } from './helpers'
import type { APIRequestContext, BrowserContext, Locator, Page, Route } from '@playwright/test'

const PROJECT = 'zz-listkeys'
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const DPROJECT = 'zz-listkeys-defects'
const DEFECTS = `/projects/${DPROJECT}/defects`
/** defects written by hand: with the confirmed one and the two suggestions
 *  and the mute the flat list holds 48 rows */
const HAND = 44
const OPEN_ONES = 20
const CLOSED_ONES = 8
/** the flat list's rows: 2 suggestions, 45 defects, 1 mute */
const DEFECT_ROWS = 48
const RUNS = `/projects/${PROJECT}/testruns`
const CASES = `/projects/${PROJECT}/testcases`
/** the runs seeded: every fifth failed, so 60 passed (past one read of 50) */
const RUN_COUNT = 75
/** the test cases seeded (the first run carries them all) */
const CASE_COUNT = 60

const ref = (n: number) => `lk-${String(n).padStart(3, '0')}`
const two = (n: number) => String(n).padStart(2, '0')

// ── the world ────────────────────────────────────────────────────────────

async function seed(api: APIRequestContext) {
  const listed = await api.get(`/api/v1/projects/${PROJECT}/testruns?limit=1`)
  const have = listed.ok() ? ((await listed.json()).page?.total ?? 0) : 0
  if (have >= RUN_COUNT) return
  // a fixed past hour, so the order and the durations are the same on any seed
  const start = Date.now() - 6 * 3_600_000
  for (let n = have + 1; n <= RUN_COUNT; n++) {
    const made = await api.post(`/api/v1/projects/${PROJECT}/testruns`, {
      data: { external_ref: ref(n), title: n % 3 === 0 ? `Nightly battery ${n}` : ref(n) },
    })
    expect(made.status(), `run ${n} created`).toBe(201)
    const body = await made.json()
    const id = (body.data ?? body).id as string
    const cases = n === 1 ? CASE_COUNT : 1
    const results = Array.from({ length: cases }, (_, i) => ({
      uuid: `lk-${n}-${i}-${start}`,
      historyId: `lk-case-${i + 1}`,
      name: `case ${two(i + 1)}`,
      fullName: `zz.area${(i % 3) + 1}.case${two(i + 1)}`,
      status: n % 5 === 0 ? 'failed' : 'passed',
      stage: 'finished',
      start: start + n * 60_000 + i * 10,
      stop: start + n * 60_000 + i * 10 + 5,
    }))
    const up = await api.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, { data: results })
    expect(up.ok(), `run ${n} results`).toBe(true)
    if (n <= 5) {
      // five runs carry a property; the rest are its "no value" group
      const env = await api.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, {
        multipart: { file: { name: 'environment.properties', mimeType: 'text/plain', buffer: Buffer.from('lk=yes\n') } },
      })
      expect(env.ok(), `run ${n} property upload`).toBe(true)
    }
    const done = await api.post(`/api/v1/projects/${PROJECT}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } })
    expect(done.ok(), `run ${n} finished`).toBe(true)
  }
}

/** the defects' project; the run of its report's Defects tab */
let defectRun = ''

async function seedDefects(api: APIRequestContext) {
  const base = `/api/v1/projects/${DPROJECT}`
  const external = 'lkd-run'
  const runs = await api.get(`${base}/testruns?limit=10`)
  if (runs.ok()) {
    const held = ((await runs.json()).data ?? []) as Array<{ id: string; externalRef?: string; external_ref?: string }>
    defectRun = held.find((r) => (r.externalRef ?? r.external_ref) === external)?.id ?? ''
  }
  if (!defectRun) {
    const made = await api.post(`${base}/testruns`, { data: { external_ref: external, title: 'List keys defects' } })
    expect(made.status(), 'the defects run created').toBe(201)
    const body = await made.json()
    defectRun = (body.data ?? body).id as string
    const start = Date.now() - 3_600_000
    const results = ['the token was refused', 'the voucher was ignored', 'the total was off by one'].map((message, i) => ({
      uuid: `lkd-${i}-${start}`,
      historyId: `lkd-case-${i + 1}`,
      name: `shop ${i + 1}`,
      fullName: `zz.shop.case${i + 1}`,
      status: 'failed',
      stage: 'finished',
      start: start + i * 10,
      stop: start + i * 10 + 5,
      statusDetails: { message },
    }))
    expect((await api.post(`${base}/testruns/${defectRun}/results`, { data: results })).ok(), 'its results').toBe(true)
    expect((await api.post(`${base}/testruns/${defectRun}/finish`, { data: { finish_reason: 'explicit' } })).ok()).toBe(true)
    const queue = `${base}/triage/queue?state=open&limit=10`
    await expect.poll(async () => ((await (await api.get(queue)).json()).data ?? []).length, { message: 'three suggestions', timeout: 30_000 }).toBe(3)
    const first = (((await (await api.get(queue)).json()).data ?? []) as Array<{ id: string; sampleMessage?: string }>).find((q) =>
      (q.sampleMessage ?? '').includes('token'),
    )!
    expect((await api.post(`${base}/triage/queue/${first.id}/confirm`, { data: {} })).ok(), 'one confirmed').toBe(true)
  }
  const counted = await api.get(`${base}/defects?limit=1&state=all`)
  const have = ((await counted.json()).page?.total ?? 1) as number
  for (let n = have; n <= HAND; n++) {
    const made = await api.post(`${base}/defects`, {
      data: { title: `lkd defect ${two(n)}`, category: ['product', 'test', 'env'][n % 3] },
    })
    expect(made.status(), `defect ${n}`).toBe(201)
    const id = (await made.json()).data.id as string
    const to = n <= OPEN_ONES ? 'known' : n <= OPEN_ONES + CLOSED_ONES ? 'invalid' : ''
    if (!to) continue
    const moved = await api.post(`${base}/defects/${id}/transition`, { data: { to, note: 'list keys' } })
    expect(moved.ok(), `defect ${n} to ${to}: ${await moved.text()}`).toBe(true)
  }
  const mutes = await api.get(`${base}/mutes?limit=1`)
  if (!((await mutes.json()).page?.total ?? 0)) {
    const cases = ((await (await api.get(`${base}/testcases?limit=5`)).json()).data ?? []) as Array<{ id: string }>
    const muted = await api.post(`${base}/mutes`, { data: { caseId: cases[0]!.id, reason: 'list keys mute' } })
    expect(muted.status(), `mute: ${await muted.text()}`).toBe(201)
  }
}

test.beforeAll(async ({ playwright }) => {
  test.setTimeout(240_000)
  const api = await playwright.request.newContext({ baseURL: BASE })
  await seed(api)
  await seedDefects(api)
  await api.dispose()
})

// ── the lists ────────────────────────────────────────────────────────────

/** what counts as a list's own: its rows and heads, never its column heads */
const IN_RUNS = '[data-testid="testrun-table"] tbody, [data-testid="testrun-rows"]'
const IN_GROUPED = '[data-testid="grouped-runs"] tbody, [data-testid="grouped-rows"]'
const IN_CASES = '[data-testid="cases-list"] ul.rows'

interface Stop {
  tag: string
  /** the row the control stands in (its link's text, a case's name) */
  text: string
  ordinal: string
  expanded: string | null
}

/** the focused control, null outside `list` */
async function focused(page: Page, list: string): Promise<Stop | null> {
  return page.evaluate((selector) => {
    const el = document.activeElement as HTMLElement | null
    if (!el || !el.closest(selector)) return null
    const row = el.closest('.tor-list-row, .gnote-row, .gnote-li')
    return {
      tag: el.tagName.toLowerCase() + (el.getAttribute('type') === 'checkbox' ? '[checkbox]' : ''),
      text: (el.getAttribute('aria-label') || el.textContent || '').trim().replace(/\s+/g, ' '),
      ordinal: row?.querySelector('.ord')?.textContent?.trim() ?? '',
      expanded: el.getAttribute('aria-expanded'),
    }
  }, list)
}

const at = async (page: Page, list: string) => (await focused(page, list))?.text ?? null

/** Tab until the focus stands in the list; the presses it took */
async function tabIn(page: Page, list: string): Promise<number> {
  for (let i = 1; i <= 200; i++) {
    await page.keyboard.press('Tab')
    if (await focused(page, list)) return i
  }
  throw new Error(`Tab never reached ${list}`)
}

/** from the first stop inside: every stop until the focus leaves the list
 *  (capped: at the base a windowed list mounts more rows at each Tab) */
async function tabThrough(page: Page, list: string, cap = 160): Promise<Stop[]> {
  const stops: Stop[] = []
  for (let stop = await focused(page, list); stop && stops.length < cap; stop = await focused(page, list)) {
    stops.push(stop)
    await page.keyboard.press('Tab')
  }
  return stops
}

async function times(page: Page, key: string, n: number) {
  for (let i = 0; i < n; i++) await page.keyboard.press(key)
}

async function openRuns(page: Page, query = '') {
  await page.goto(RUNS + query)
  await appReady(page)
  const list = query.includes('group_by') ? IN_GROUPED : IN_RUNS
  await expect(page.locator(list).locator('a, button').first()).toBeVisible()
}

async function openCases(page: Page, tree = false) {
  await page.goto(CASES + (tree ? '?view=tree' : ''))
  await appReady(page)
  await expect(page.locator(IN_CASES).locator('.crow-open').first()).toBeVisible()
  // the walk has pulled every page
  await expect(page.getByTestId('cases-list')).toHaveAttribute('data-loaded', String(CASE_COUNT))
}

const TIERS = [
  { width: 1440, height: 900 },
  { width: 390, height: 844 },
]

// ── J5 ───────────────────────────────────────────────────────────────────

for (const tier of TIERS) {
  const where = `@${tier.width}`

  test.describe(`J5 ${where}`, () => {
    test.use({ viewport: tier })

    test(`Test runs flat ${where}: one stop, End and the arrows reach unmounted rows, back enters at the row`, async ({ page }) => {
      await openRuns(page)
      await tabIn(page, IN_RUNS)
      expect.soft(await at(page, IN_RUNS), 'Tab enters at the first row').toBe(ref(RUN_COUNT))
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_RUNS), 'the next Tab leaves the list').toBeNull()
      await page.keyboard.press('Shift+Tab')
      expect.soft(await at(page, IN_RUNS), 'Shift+Tab comes back to the stop').toBe(ref(RUN_COUNT))

      const far = page.getByRole('link', { name: ref(RUN_COUNT - 40), exact: true })
      await expect(far, 'the 41st row is not mounted yet').toHaveCount(0)
      await times(page, 'ArrowDown', 40)
      await expect.soft(far, 'down 40 times: the 41st row has the focus').toBeFocused()
      await expect.soft(far).toBeInViewport()
      await page.keyboard.press('End')
      const last = page.getByRole('link', { name: ref(1), exact: true })
      await expect.soft(last, 'End: the last row has the focus').toBeFocused()
      await expect.soft(last).toBeInViewport()
      await page.keyboard.press('ArrowDown')
      await expect.soft(last, 'at the end the key does nothing').toBeFocused()
      await page.keyboard.press('Home')
      const first = page.getByRole('link', { name: ref(RUN_COUNT), exact: true })
      await expect.soft(first, 'Home: the first row').toBeFocused()
      await expect.soft(first).toBeInViewport()
      await page.keyboard.press('ArrowUp')
      await expect.soft(first).toBeFocused()

      // the stop stays enterable while its row is scrolled far away
      await page.keyboard.press('End')
      await expect.soft(last).toBeFocused()
      await page.keyboard.press('Shift+Tab')
      await page.evaluate(() => {
        for (const el of [document.querySelector('main.content'), document.scrollingElement]) el?.scrollTo(0, 0)
      })
      await page.keyboard.press('Tab')
      await expect.soft(last, 'Tab enters at the row last focused, scrolled away or not').toBeFocused()

      // back from a test run that is not the first: a row far down
      await page.keyboard.press('Home')
      await times(page, 'ArrowDown', 2)
      const third = page.getByRole('link', { name: ref(RUN_COUNT - 2), exact: true })
      await expect.soft(third).toBeFocused()
      await page.keyboard.press('Enter')
      await expect(page).toHaveURL(/\/testruns\/[^/]+\/report/)
      await page.goBack()
      await expect(page.locator(IN_RUNS).locator('a').first()).toBeVisible()
      await tabIn(page, IN_RUNS)
      expect.soft(await at(page, IN_RUNS), 'back: Tab enters at the run left').toBe(ref(RUN_COUNT - 2))
    })

    test(`Test runs grouped ${where}: one stop, the heads open and close, back enters at the group's head`, async ({ page }) => {
      await openRuns(page, '?group_by=verdict')
      await tabIn(page, IN_GROUPED)
      let stop = await focused(page, IN_GROUPED)
      expect.soft(stop?.text, 'Tab enters at the first head').toBe('Expand passed')
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_GROUPED), 'the next Tab leaves the list').toBeNull()
      await page.keyboard.press('Shift+Tab')

      await page.keyboard.press('ArrowLeft')
      expect.soft(await at(page, IN_GROUPED), 'left on a closed head stays closed').toBe('Expand passed')
      await page.keyboard.press('ArrowDown')
      expect.soft(await at(page, IN_GROUPED), 'down: the next head').toBe('Expand failed')
      await page.keyboard.press('ArrowRight')
      await expect(page.getByRole('link', { name: ref(RUN_COUNT), exact: true }), 'right opens').toBeVisible()
      stop = await focused(page, IN_GROUPED)
      expect.soft(stop?.text, 'the head keeps the focus').toBe('Collapse failed')
      await page.keyboard.press('ArrowRight')
      expect.soft(await at(page, IN_GROUPED), 'right on an open head stays open').toBe('Collapse failed')
      await page.keyboard.press('ArrowDown')
      expect.soft(await at(page, IN_GROUPED), 'down: the first run of the group').toBe(ref(RUN_COUNT))
      await page.keyboard.press('ArrowRight')
      await page.keyboard.press('ArrowLeft')
      expect.soft(await at(page, IN_GROUPED), 'left and right on a row do nothing').toBe(ref(RUN_COUNT))
      await page.keyboard.press('ArrowDown')
      expect.soft(await at(page, IN_GROUPED)).toBe(ref(RUN_COUNT - 5))
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_GROUPED), 'one stop with a group open').toBeNull()
      await page.keyboard.press('Shift+Tab')
      expect.soft(await at(page, IN_GROUPED), 'the stop is the row left').toBe(ref(RUN_COUNT - 5))
      await page.keyboard.press('Home')
      expect.soft(await at(page, IN_GROUPED), 'Home: the first head').toBe('Expand passed')
      await page.keyboard.press('End')
      expect.soft(await at(page, IN_GROUPED), "End: the open group's foot").toMatch(/^Show \d+ more$/)

      // open a run by key, come back: the groups are closed again
      await page.keyboard.press('ArrowUp')
      await page.keyboard.press('Enter')
      await expect(page).toHaveURL(/\/testruns\/[^/]+\/report/)
      await page.goBack()
      await expect(page.locator(IN_GROUPED).locator('button').first()).toBeVisible()
      await tabIn(page, IN_GROUPED)
      expect.soft(await at(page, IN_GROUPED), "back: Tab enters at its group's head").toBe('Expand failed')
    })

    test(`Test runs grouped ${where}: the head's filter verb is a stop on the current head alone`, async ({ page }) => {
      // two heads: the runs that carry the property, then the no value group
      // with its filter verb
      await openRuns(page, '?group_by=lk')
      await tabIn(page, IN_GROUPED)
      expect.soft((await tabThrough(page, IN_GROUPED)).map((s) => s.text), 'on the first head the other head\'s verb is no stop').toEqual([
        'Expand yes',
      ])
      await openRuns(page, '?group_by=lk')
      await tabIn(page, IN_GROUPED)
      await page.keyboard.press('ArrowDown')
      expect.soft((await tabThrough(page, IN_GROUPED)).map((s) => s.text), 'the current head and its verb').toEqual([
        'Expand no value',
        'Filter the list to the runs with no lk',
      ])
    })

    for (const tree of [false, true]) {
      test(`Test cases ${tree ? 'tree' : 'flat'} ${where}: one stop, End and the arrows reach unmounted rows, back enters at the row`, async ({ page }) => {
        await openCases(page, tree)
        await tabIn(page, IN_CASES)
        const top = await focused(page, IN_CASES)
        await page.keyboard.press('Tab')
        expect.soft(await focused(page, IN_CASES), 'the next Tab leaves the list').toBeNull()
        await page.keyboard.press('Shift+Tab')
        expect.soft(await at(page, IN_CASES), 'Shift+Tab comes back to the stop').toBe(top?.text ?? '')

        // the walk's order, read by the arrows themselves from the top
        const names: string[] = [top!.text]
        for (let i = 0; i < 40; i++) {
          await page.keyboard.press('ArrowDown')
          names.push((await at(page, IN_CASES)) ?? '(left the list)')
        }
        expect.soft(new Set(names).size, 'down 40 times: 41 distinct rows, the focus never lost').toBe(41)
        if (!tree) expect.soft((await focused(page, IN_CASES))?.ordinal, 'the 41st row').toBe('41')
        await expect.soft(page.locator(':focus')).toBeInViewport()
        await page.keyboard.press('End')
        const end = await focused(page, IN_CASES)
        expect.soft(end, 'End: the focus stays on a row').not.toBeNull()
        if (!tree) expect.soft(end?.ordinal, 'the last row').toBe(String(CASE_COUNT))
        await expect.soft(page.locator(':focus')).toBeInViewport()
        await page.keyboard.press('ArrowDown')
        expect.soft(await at(page, IN_CASES), 'at the end the key does nothing').toBe(end?.text ?? '')
        await page.keyboard.press('Home')
        expect.soft(await at(page, IN_CASES), 'Home: the first row').toBe(top?.text ?? '')

        if (tree) {
          expect.soft((await focused(page, IN_CASES))?.expanded, 'the first row is an open group').toBe('true')
          await page.keyboard.press('ArrowLeft')
          expect.soft((await focused(page, IN_CASES))?.expanded, 'left closes it').toBe('false')
          await page.keyboard.press('ArrowRight')
          expect.soft((await focused(page, IN_CASES))?.expanded, 'right opens it').toBe('true')
        }

        // the stop stays enterable while its row is scrolled far away: the
        // list's own scroller back at the top, the window without the row
        await page.keyboard.press('End')
        const far = await focused(page, IN_CASES)
        await page.keyboard.press('Shift+Tab')
        await page.getByTestId('cases-list').evaluate((el) => el.scrollTo(0, 0))
        await expect(page.getByTestId('cases-list')).toHaveAttribute('data-vstart', '0')
        await page.keyboard.press('Tab')
        expect.soft(await focused(page, IN_CASES), 'Tab enters at the row last focused, scrolled away or not').toEqual(far)
        await page.keyboard.press('Home')

        // back to the list from a case that is not the first
        await times(page, 'ArrowDown', 3)
        const left = await focused(page, IN_CASES)
        expect.soft(left?.text).toMatch(/^Open case/)
        await page.keyboard.press('Enter')
        await expect(page).toHaveURL(/case=|\/testcases\/[^/?]+/)
        if (tier.width >= 1024) {
          // the pane opened beside the list: leave the page first
          await page.locator('nav.sidenav a[href$="/testruns"]').click()
          await expect(page).toHaveURL(/\/testruns$/)
        }
        await page.goBack()
        await expect(page.getByTestId('cases-list')).toHaveAttribute('data-loaded', String(CASE_COUNT))
        await tabIn(page, IN_CASES)
        expect.soft(await at(page, IN_CASES), 'back: Tab enters at the row left').toBe(left?.text ?? '')
      })
    }
  })
}

// ── J5a ──────────────────────────────────────────────────────────────────

/** the next read of a group's rows, held until the test answers it */
function holdNext(page: Page, match: (url: URL) => boolean) {
  let held: (route: Route) => void
  const caught = new Promise<Route>((resolve) => (held = resolve))
  let armed = true
  const handler = async (route: Route) => {
    if (!armed) return route.fallback()
    armed = false
    held(route)
  }
  const ready = page.route((url) => url.pathname.endsWith(`/projects/${PROJECT}/testruns`) && match(url), handler)
  return { ready, caught }
}

/** a group's own rows read (not the walk's flat read, not the aggregate) */
const rowsRead = (url: URL) => (url.searchParams.get('filter') ?? '').includes('verdict==')
const refuse = (route: Route) => route.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"code":"x","message":"refused"}}' })

for (const tier of TIERS) {
  const where = `@${tier.width}`

  test.describe(`J5a ${where}`, () => {
    test.use({ viewport: tier })
    // the live stream never answers: a refresh it starts reads the open
    // groups again, and a group's control is off while its read runs
    test.beforeEach(async ({ page }) => {
      await page.route('**/api/v1/events**', () => {})
    })

    /** the focus on the passed group's foot, the group open */
    async function atFoot(page: Page) {
      await openRuns(page, '?group_by=verdict')
      await tabIn(page, IN_GROUPED)
      await page.keyboard.press('ArrowRight')
      await expect(page.getByRole('link', { name: ref(RUN_COUNT - 1), exact: true })).toBeVisible()
      await times(page, 'ArrowDown', 10)
      const tenth = await at(page, IN_GROUPED)
      expect(tenth, "the tenth passed run: the group's last shown").toBe(ref(RUN_COUNT - 12))
      await page.keyboard.press('ArrowDown')
      expect(await at(page, IN_GROUPED), 'down from the last shown run').toBe('Show 50 more')
    }
    /** count, from now on, the times the focus left a control for no other:
     *  a control disabled or dropped under the focus lets it fall */
    const watchPage = (page: Page) =>
      page.evaluate(() => {
        const w = window as unknown as { lkFell: number }
        w.lkFell = 0
        document.addEventListener('focusout', (e) => (w.lkFell += e.relatedTarget ? 0 : 1), true)
      })
    const fell = (page: Page) => page.evaluate(() => (window as unknown as { lkFell: number }).lkFell)

    /** the n-th passed run from the newest (every fifth number is failed) */
    const passed = (n: number) => ref(Array.from({ length: RUN_COUNT }, (_, i) => RUN_COUNT - i).filter((r) => r % 5 !== 0)[n - 1]!)
    /** the n-th failed run from the newest: 15 in all, so the group's one
     *  read brings every row and its last "Show n more" reveals without one */
    const failed = (n: number) => ref(Array.from({ length: RUN_COUNT }, (_, i) => RUN_COUNT - i).filter((r) => r % 5 === 0)[n - 1]!)

    test(`"Show n more" ${where}: the first run it brought; held, the head waits; refused, the verb again`, async ({ page }) => {
      await atFoot(page)
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_GROUPED), "the note's control is a stop of the walk").toBeNull()
      await page.keyboard.press('Shift+Tab')
      expect.soft(await at(page, IN_GROUPED)).toBe('Show 50 more')
      // four presses reveal rows already read
      for (let press = 1; press <= 4; press++) {
        await page.keyboard.press('Enter')
        await expect.soft(page.locator(':focus'), `press ${press}: the first run it brought`).toHaveText(passed(press * 10 + 1))
        await page.keyboard.press('End')
        await page.keyboard.press('ArrowUp')
        expect.soft(await at(page, IN_GROUPED), `after press ${press}`).toBe(`Show ${60 - (press + 1) * 10} more`)
      }
      // the fifth reads: refused, the verb that stands takes the focus back
      await watchPage(page)
      const first = holdNext(page, rowsRead)
      await first.ready
      await page.keyboard.press('Enter')
      const read = await first.caught
      await expect.soft(page.locator(':focus'), 'while the read runs the head waits').toHaveText('Collapse passed')
      await refuse(read)
      await expect.soft(page.locator(':focus'), 'a refused read: the verb again').toHaveText('Show 10 more')
      const second = holdNext(page, rowsRead)
      await second.ready
      await page.keyboard.press('Enter')
      const again = await second.caught
      await expect.soft(page.locator(':focus')).toHaveText('Collapse passed')
      await again.fallback()
      await expect.soft(page.locator(':focus'), 'the first run the read brought').toHaveText(passed(51))
      await expect.soft(page.locator(':focus')).toBeInViewport()
      expect.soft(await fell(page), 'never the page, not for a frame').toBe(0)
    })

    test(`"Show n more" ${where}: a read that brings no run goes to the last shown run`, async ({ page }) => {
      await atFoot(page)
      for (let press = 1; press <= 4; press++) {
        await page.keyboard.press('Enter')
        await expect(page.locator(':focus')).toHaveText(passed(press * 10 + 1))
        await page.keyboard.press('End')
        await page.keyboard.press('ArrowUp')
      }
      const held = holdNext(page, rowsRead)
      await held.ready
      await page.keyboard.press('Enter')
      const read = await held.caught
      await expect.soft(page.locator(':focus')).toHaveText('Collapse passed')
      await read.fulfill({ status: 200, contentType: 'application/json', body: '{"data":[],"page":{"total":60}}' })
      await expect.soft(page.locator(':focus'), 'never the page: the last shown run').toHaveText(passed(50))
    })

    test(`"Show n more" ${where}: the last one, of a group whose rows are all loaded, goes to the first run it revealed, never the page`, async ({ page }) => {
      // the failed group holds 15 runs: its one read brought them all, 10
      // show, and this press reveals the rest and takes its own control away
      await openRuns(page, '?group_by=verdict')
      await tabIn(page, IN_GROUPED)
      await page.keyboard.press('ArrowDown')
      expect(await at(page, IN_GROUPED), 'down: the failed head').toBe('Expand failed')
      await page.keyboard.press('ArrowRight')
      await expect(page.getByRole('button', { name: /Show 5 more/ }), 'the expand shows 10 of 15').toBeVisible()
      await page.keyboard.press('End')
      expect(await at(page, IN_GROUPED), "End: the group's last control").toBe('Show 5 more')
      await watchPage(page)
      await page.keyboard.press('Enter')
      await expect.soft(page.locator(':focus'), 'the first run it revealed').toHaveText(failed(11))
      expect.soft(await fell(page), 'never the page, not for a frame').toBe(0)
      await expect(page.getByRole('button', { name: /Show \d+ more/ }), 'its control left with the note').toHaveCount(0)
    })

    test(`Retry ${where}: the arrows reach it; Enter waits on the head, then Retry again, then the first run`, async ({ page }) => {
      // every rows read refused: the head's focus reads ahead of the expand
      const all = (url: URL) => url.pathname.endsWith(`/projects/${PROJECT}/testruns`) && rowsRead(url)
      await page.route(all, refuse)
      await openRuns(page, '?group_by=verdict')
      await tabIn(page, IN_GROUPED)
      await page.keyboard.press('ArrowRight')
      await expect(page.getByTestId('group-load-failed')).toBeVisible()
      await page.keyboard.press('ArrowDown')
      expect.soft(await at(page, IN_GROUPED), 'down from the head of a refused group').toBe('Retry')
      await page.unroute(all, refuse)
      await watchPage(page)
      for (const answer of ['refused', 'read'] as const) {
        const held = holdNext(page, rowsRead)
        await held.ready
        await page.keyboard.press('Enter')
        const read = await held.caught
        await expect.soft(page.locator(':focus'), 'while the read runs the head waits').toHaveText('Collapse passed')
        if (answer === 'refused') {
          await refuse(read)
          await expect.soft(page.locator(':focus'), 'a second refusal: Retry').toHaveText('Retry')
        } else {
          await read.fallback()
          await expect.soft(page.locator(':focus'), 'the first run it brought').toHaveText(passed(1))
        }
      }
      expect.soft(await fell(page), 'never the page, not for a frame').toBe(0)
    })

    test(`"Show all n in this group" ${where}: the arrows reach it; Enter waits on the head, then the first run it brought`, async ({ page }) => {
      await openRuns(page, '?group_by=verdict&latest_per_group=1')
      await expect(page.getByTestId('group-show-all').first()).toBeVisible()
      await tabIn(page, IN_GROUPED)
      await times(page, 'ArrowDown', 2)
      expect.soft(await at(page, IN_GROUPED), "down from the group's one run").toBe('Show all 60 in this group')
      await watchPage(page)
      const held = holdNext(page, rowsRead)
      await held.ready
      await page.keyboard.press('Enter')
      const read = await held.caught
      await expect.soft(page.locator(':focus'), 'while the read runs the head waits').toHaveText('Collapse passed')
      await read.fallback()
      await expect.soft(page.locator(':focus'), 'the first run it brought').toHaveText(passed(2))
      expect.soft(await fell(page), 'never the page, not for a frame').toBe(0)
    })
  })
}

test.describe('J5a Unassigned runs @390', () => {
  test.use({ viewport: TIERS[1]! })

  test('keeps its three stops a row: the row, the run, the picker', async ({ page }) => {
    await page.goto(`/projects/${PROJECT}/milestones?tab=unassigned`)
    await appReady(page)
    const rows = page.locator('[data-testid="unassigned-rows"] li.tor-list-row')
    await expect(rows.first()).toBeVisible()
    await tabIn(page, '[data-testid="unassigned-rows"]')
    const seen: string[] = []
    for (let i = 0; i < 6; i++) {
      seen.push(
        await page.evaluate(() => {
          const el = document.activeElement!
          return el.tagName === 'LI' ? 'row' : el.tagName === 'A' ? 'run' : 'picker'
        }),
      )
      await page.keyboard.press('Tab')
    }
    expect(seen).toEqual(['row', 'run', 'picker', 'row', 'run', 'picker'])
  })
})

// ── J6 ───────────────────────────────────────────────────────────────────

/** a press on the focused control; the tab it opened, if one did */
async function pressForTab(context: BrowserContext, page: Page, key: string): Promise<Page | null> {
  const opened = context.waitForEvent('page', { timeout: 3000 }).catch(() => null)
  await page.keyboard.press(key)
  return opened
}

for (const tier of TIERS) {
  const where = `@${tier.width}`

  test.describe(`J6 ${where}`, () => {
    test.use({ viewport: tier })

    for (const query of ['', '?group_by=verdict']) {
      test(`${query ? 'grouped' : 'flat'} Test runs ${where}: Ctrl+Enter opens a new tab, Enter the run`, async ({ page, context }) => {
        await openRuns(page, query)
        if (query) await page.locator(IN_GROUPED).locator('button[aria-expanded]').first().click()
        const link = page.getByRole('link', { name: ref(query ? RUN_COUNT - 1 : RUN_COUNT), exact: true })
        await expect(link).toBeVisible()
        const list = page.url()
        // flat: the press lands on the list's stop, reached by Tab as a
        // reader reaches it; grouped: on a run's link
        if (query) await link.focus()
        else await tabIn(page, IN_RUNS)
        const opened = await pressForTab(context, page, 'Control+Enter')
        expect(opened, 'Ctrl+Enter opens a new tab').not.toBeNull()
        await expect(opened!).toHaveURL(/\/testruns\/[^/]+\/report/)
        expect(page.url(), 'the list stays').toBe(list)
        await opened!.close()
        await link.focus()
        await page.keyboard.press('Enter')
        await expect(page).toHaveURL(/\/testruns\/[^/]+\/report/)
      })
    }

    test(`Test runs ${where}: Space opens`, async ({ page }) => {
      await openRuns(page)
      await tabIn(page, IN_RUNS)
      await page.keyboard.press('Space')
      await expect(page).toHaveURL(/\/testruns\/[^/]+\/report/)
    })
  })
}

test.describe('C12 @1440: Space on a wide grouped run', () => {
  // low enough that the open group's rows overflow: a Space has a page to scroll
  test.use({ viewport: { width: 1440, height: 500 } })

  /** the run a cell hid: shown again after it, a cell that timed out too */
  let hiddenId = ''
  test.afterEach(async ({ page }) => {
    if (!hiddenId) return
    const shown = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${hiddenId}/unhide`, { data: {} })
    expect(shown.ok(), 'the run is shown again').toBe(true)
    hiddenId = ''
  })

  // fix-reader-visible-defects R15: the row's keys press the run's own link,
  // so the address is the link's (a hidden run's `?show=hidden` included)
  for (const hidden of [false, true]) {
    test(`grouped Test runs @1440: Space opens ${hidden ? 'a hidden run' : 'a run'} at its link's address, the list unscrolled`, async ({ page }) => {
      const external = ref(RUN_COUNT - 1)
      const listed = await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=10`)
      const runs = (await listed.json()).data as Array<{ id: string; externalRef?: string }>
      const id = runs.find((r) => r.externalRef === external)?.id
      expect(id, `${external} is listed`).toBeTruthy()
      if (hidden) {
        const put = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/hide`, { data: {} })
        expect(put.ok(), 'the run is hidden').toBe(true)
        hiddenId = id!
      }
      await openRuns(page, `?group_by=verdict${hidden ? '&show=hidden' : ''}`)
      await page.locator(IN_GROUPED).locator('button[aria-expanded]').first().click()
      const link = page.getByRole('link', { name: external, exact: true })
      await expect(link).toBeVisible()
      const href = (await link.getAttribute('href'))!
      expect(href.includes('show=hidden'), `the link's address: ${href}`).toBe(hidden)
      const list = page.url()
      await link.focus()
      // the app scrolls inside its content pane: a Space left to the browser would move it
      const content = page.locator('main.content')
      const scrolled = () => content.evaluate((el) => el.scrollTop)
      expect(await content.evaluate((el) => el.scrollHeight - el.clientHeight), 'the list can scroll').toBeGreaterThan(0)
      expect(await scrolled(), 'and stands at its top').toBe(0)
      await page.evaluate(() =>
        window.addEventListener('keydown', (e) => {
          if (e.key === ' ') document.body.dataset.spacePrevented = String(e.defaultPrevented)
        }),
      )
      // (Shift+Space scrolls up: nothing to move on a pane at its top)
      for (const press of ['Shift+Space', 'Control+Space', 'Alt+Space']) {
        await page.keyboard.press(press)
        expect.soft(await page.evaluate(() => document.body.dataset.spacePrevented), `${press} stays the browser's`).toBe('false')
        expect(page.url(), `${press} opens nothing`).toBe(list)
      }
      await link.focus()
      await page.keyboard.press('Space')
      await expect(page).toHaveURL(new URL(href, BASE).href)
      expect.soft(await page.evaluate(() => document.body.dataset.spacePrevented), 'the press is the row\'s, not the page\'s').toBe('true')
      expect.soft(await scrolled(), 'the pane has not scrolled').toBe(0)
    })
  }
})

// ── R6: every press on a run opens the address its link carries ──────────
//
// A hidden run's tree and report mount answer 404 at the right address today
// (openspec fix-false-claims-rest, design "Returned": the server's tree does
// not read `show`), so these cells assert the address and the header and take
// no fetch guard.

/** the run each cell opens: the list's second row, and the first of the
 *  grouped list's passed group */
const OPENED = ref(RUN_COUNT - 1)
/** the run a cell of C10 opens beside a hidden one: not hidden */
const SHOWN = ref(RUN_COUNT - 2)

async function runId(api: APIRequestContext, external: string): Promise<string> {
  const listed = await api.get(`/api/v1/projects/${PROJECT}/testruns?limit=10&show=hidden`)
  const runs = (await listed.json()).data as Array<{ id: string; externalRef?: string }>
  const id = runs.find((r) => r.externalRef === external)?.id
  expect(id, `${external} is listed`).toBeTruthy()
  return id!
}

type Form = 'flat' | 'grouped' | 'cards'

/** Test runs under ?show=hidden in `form`: the run's own row or card */
async function listHidden(page: Page, form: Form, id: string): Promise<Locator> {
  await page.goto(`${RUNS}?show=hidden${form === 'grouped' ? '&group_by=verdict' : ''}`)
  await appReady(page)
  if (form === 'grouped') {
    await page.locator(IN_GROUPED).locator('button[aria-expanded]').first().click()
    return page.locator(IN_GROUPED).locator(`[data-testrun="${id}"]`)
  }
  if (form === 'cards') {
    const wide = (page.viewportSize()?.width ?? 0) > 640
    if (wide) await page.getByTestId('runs-view-cards').click()
    else {
      await page.getByTestId('testruns-toolbar-more').click()
      await page.getByTestId('more-view').click()
    }
    return page.getByTestId('runs-cards').locator(`[data-testrun="${id}"]`)
  }
  return page.locator(IN_RUNS).locator(`[data-testrun="${id}"]`)
}

type Press = 'Enter' | 'Space' | 'press'

/** open the run from its row or card: a key on its stop (the row's link, the
 *  card itself), or a pointer's press on the row or card away from the link */
async function openFrom(page: Page, form: Form, row: Locator, press: Press) {
  await expect(row).toBeVisible()
  if (press === 'press') {
    // the status word: on the row, never on one of its controls
    if (form === 'cards') await row.click()
    else await row.locator('.tor-status-label').last().click()
    return
  }
  const stop = form === 'cards' ? row : row.locator('a[data-walk]')
  await stop.focus()
  await page.keyboard.press(press)
}

/** the screen the press arrived on, shot first when asked for, then held to
 *  the link's address and the run's name in the header */
async function arrivedAt(page: Page, href: string, name: string, shot?: string) {
  const header = page.locator('.rp-panehead h1', { hasText: name })
  await expect(header.or(page.getByText('Test run not found')).first()).toBeVisible()
  const dir = process.env.TOR_SHOTS_DIR
  if (dir && shot) {
    mkdirSync(dir, { recursive: true })
    await page.waitForTimeout(1_200)
    const png = await page.screenshot({ path: join(dir, `${shot}.png`), animations: 'disabled', caret: 'hide', mask: [page.getByTestId('nav-info-text')] })
    const sha256 = createHash('sha256').update(png).digest('hex')
    console.log(`shot ${process.env.TOR_SHOTS_SIDE ?? ''}@${process.env.TOR_SHOTS_COMMIT ?? ''} ${shot}.png sha256=${sha256} address=${page.url().replace(BASE, '')}`)
    // read, not asserted: the screen reached is a screen that already stands
    const axe = await new AxeBuilder({ page }).analyze()
    console.log(`axe ${shot}: ${axe.violations.map((v) => `${v.id} (${v.nodes.length})`).join(', ') || 'no violation'}`)
  }
  await expect.soft(header, 'the report\'s header names the run').toHaveText(name)
  await expect(page, 'the press ends at the link\'s own address').toHaveURL(new URL(href, BASE).href)
}

const linkOf = (form: Form, row: Locator, id: string) =>
  form === 'cards'
    // a card holds no link: the address the other forms' links carry
    ? Promise.resolve(`/spaces/general/projects/${PROJECT}/testruns/${id}/report?show=hidden`)
    : row.locator('a[data-walk]').getAttribute('href').then((h) => h!)

const PRESSED: Record<Press, string> = { Enter: 'Enter', Space: 'Space', press: "the row's press" }

test.describe('R6: a hidden run keeps its flag', () => {
  let hiddenId = ''
  test.beforeEach(async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' })
    hiddenId = await runId(page.request, OPENED)
    const put = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${hiddenId}/hide`, { data: {} })
    expect(put.ok(), 'the run is hidden').toBe(true)
  })
  test.afterEach(async ({ page }) => {
    const shown = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${hiddenId}/unhide`, { data: {} })
    expect(shown.ok(), 'the run is shown again').toBe(true)
  })

  const cells: Array<{ form: Form; width: number; presses: Press[] }> = [
    { form: 'flat', width: 1440, presses: ['Enter', 'Space', 'press'] },
    { form: 'flat', width: 820, presses: ['Enter', 'Space', 'press'] },
    { form: 'flat', width: 390, presses: ['Enter', 'Space', 'press'] },
    { form: 'grouped', width: 390, presses: ['Enter', 'Space', 'press'] },
    { form: 'cards', width: 1440, presses: ['Enter', 'press'] },
    { form: 'cards', width: 390, presses: ['Enter', 'press'] },
  ]
  for (const { form, width, presses } of cells) {
    for (const press of presses) {
      test(`R6 ${form} @${width}: ${PRESSED[press]} opens a hidden run at its link's address`, async ({ page }) => {
        await page.setViewportSize({ width, height: width === 390 ? 844 : 900 })
        const row = await listHidden(page, form, hiddenId)
        await expect(row).toBeVisible()
        const href = await linkOf(form, row, hiddenId)
        expect(href, 'the link carries the flag').toContain('show=hidden')
        await openFrom(page, form, row, press)
        // the evidence of A18: Enter flat, the row's press, a card
        const shot =
          width !== 820 && ((form === 'flat' && press !== 'Space') || (form === 'cards' && press === 'press'))
            ? `hidden-${form}-${press.toLowerCase()}-${width}-light`
            : undefined
        try {
          await arrivedAt(page, href, OPENED, shot)
        } finally {
          // the view is the account's preference: back to the table
          if (form === 'cards') {
            await page.setViewportSize({ width: 1440, height: 900 })
            await page.goto(RUNS)
            await page.getByTestId('runs-view-table').click()
            await expect(page.getByTestId('testrun-table')).toBeVisible()
          }
        }
      })
    }
  }

  for (const { form, width, press } of [
    { form: 'flat', width: 1440, press: 'press' },
    { form: 'flat', width: 1440, press: 'Enter' },
    { form: 'grouped', width: 390, press: 'Enter' },
    { form: 'cards', width: 1440, press: 'press' },
  ] as const) {
    test(`R6 ${form} @${width}: ${PRESSED[press]} on a run that is not hidden, listed beside a hidden one, carries no show`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 })
      const id = await runId(page.request, SHOWN)
      const row = await listHidden(page, form, id)
      await openFrom(page, form, row, press)
      try {
        await arrivedAt(page, `/spaces/general/projects/${PROJECT}/testruns/${id}/report`, SHOWN)
        expect(new URL(page.url()).searchParams.has('show'), 'no show in the address').toBe(false)
      } finally {
        if (form === 'cards') {
          await page.goto(RUNS)
          await page.getByTestId('runs-view-table').click()
          await expect(page.getByTestId('testrun-table')).toBeVisible()
        }
      }
    })
  }
})

test('J6: left and right page an open test case from its pane, and do nothing on a row', async ({ page }) => {
  await openCases(page)
  await tabIn(page, IN_CASES)
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/case=/)
  const open = () => new URL(page.url()).searchParams.get('case')
  const first = open()
  await page.keyboard.press('ArrowDown')
  const row = await at(page, IN_CASES)
  await page.keyboard.press('ArrowRight')
  // a press that pages nothing answers with nothing to wait on
  await page.waitForTimeout(500)
  expect.soft(open(), 'on a row right pages nothing').toBe(first)
  expect.soft(await at(page, IN_CASES), 'and the focus stays').toBe(row)
  await page.getByRole('button', { name: 'Next case' }).focus()
  await page.keyboard.press('ArrowRight')
  await expect.poll(open, 'from the pane, right pages').not.toBe(first)
  const second = open()
  await page.locator(IN_CASES).locator('.crow-open').nth(1).focus()
  await page.keyboard.press('ArrowLeft')
  await page.waitForTimeout(500)
  expect.soft(open(), 'on a row left pages nothing').toBe(second)
  await page.getByRole('button', { name: 'Next case' }).focus()
  await page.keyboard.press('ArrowLeft')
  await expect.poll(open, 'and left pages back').toBe(first)
})

// ── J7, J7a, J8: Defects ─────────────────────────────────────────────────

/** the Defects list: the tree, or the wide table's body */
const IN_DEFECTS = '[data-testid="registry-list"], [data-testid="registry-table"] tbody'
const IN_TAB = '[data-testid="run-defects-body"] [data-testid="registry-list"]'

const tree = (page: Page) => page.getByTestId('registry-list')
const head = (page: Page, key: string) => page.locator(`[data-group="${key}"]`)
/** the list's row that holds the focus */
const rowId = (page: Page) =>
  page.evaluate(() => document.activeElement?.closest('[data-row-id]')?.getAttribute('data-row-id') ?? null)
const box = (page: Page, id: string) => page.locator(`[data-row-id="${id}"] input[type="checkbox"]`)
async function openDefects(page: Page, query = '') {
  await page.goto(DEFECTS + query)
  await appReady(page)
  await expect(tree(page).locator('button').first()).toBeVisible()
  // every page of the walk has landed: the whole-set count, and no "loading N of M"
  await expect(page.getByTestId('tor-pane-header-count').first()).toContainText(`${DEFECT_ROWS} defects`)
  await expect(page.locator('.rl-pane-head')).not.toContainText('loading')
}

/** the flat list's ids, in its order */
const rowIds = (page: Page) => tree(page).locator('[data-row-id]').evaluateAll((els) => els.map((e) => e.getAttribute('data-row-id')!))

/** leave the list by a link of the app and come back: the lane mounts anew */
async function leaveAndBack(page: Page) {
  await page.locator(`a[href$="/projects/${DPROJECT}/testruns"]:visible`).first().click()
  await expect(page).toHaveURL(/\/testruns$/)
  await page.goBack()
  await expect(tree(page).locator('button').first()).toBeVisible()
  await expect(page.getByTestId('tor-pane-header-count').first()).toContainText(`${DEFECT_ROWS} defects`)
}

for (const tier of TIERS) {
  const where = `@${tier.width}`

  test.describe(`J7 ${where}`, () => {
    test.use({ viewport: tier })

    test(`Defects flat ${where}: one stop, End and the arrows reach the rows off screen, back enters at the row`, async ({ page }) => {
      await openDefects(page)
      const ids = await rowIds(page)
      expect(ids.length).toBe(DEFECT_ROWS)
      await tabIn(page, IN_DEFECTS)
      const top = await focused(page, IN_DEFECTS)
      expect.soft(top?.tag, 'Tab enters at a title, never a checkbox').toBe('button')
      expect.soft(await rowId(page), 'the first row').toBe(ids[0])
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_DEFECTS), 'the next Tab leaves the list').toBeNull()
      await page.keyboard.press('Shift+Tab')
      expect.soft(await rowId(page), 'Shift+Tab comes back to the stop').toBe(ids[0])

      await times(page, 'ArrowDown', 40)
      expect.soft(await rowId(page), 'down 40 times: the 41st row').toBe(ids[40])
      await expect.soft(page.locator(':focus')).toBeInViewport()
      await page.keyboard.press('End')
      expect.soft(await rowId(page), 'End: the last row').toBe(ids[DEFECT_ROWS - 1])
      await expect.soft(page.locator(':focus')).toBeInViewport()
      await page.keyboard.press('ArrowDown')
      expect.soft(await rowId(page), 'at the end the key does nothing').toBe(ids[DEFECT_ROWS - 1])
      await page.keyboard.press('Home')
      expect.soft(await rowId(page), 'Home: the first row').toBe(ids[0])
      await expect.soft(page.locator(':focus')).toBeInViewport()
      await page.keyboard.press('ArrowUp')
      expect.soft(await rowId(page)).toBe(ids[0])
      await page.keyboard.press('ArrowRight')
      await page.keyboard.press('ArrowLeft')
      expect.soft(await rowId(page), 'left and right on a row do nothing').toBe(ids[0])

      // the stop stays enterable while its row is scrolled away
      await page.keyboard.press('End')
      await page.keyboard.press('Shift+Tab')
      await page.locator('.lane-scroll').evaluate((el) => el.scrollTo(0, 0))
      await page.keyboard.press('Tab')
      expect.soft(await rowId(page), 'Tab enters at the row last focused').toBe(ids[DEFECT_ROWS - 1])

      // back from a row that is not the first
      await page.keyboard.press('Home')
      await times(page, 'ArrowDown', 3)
      await page.keyboard.press('Enter')
      await expect(page).toHaveURL(/\/defects\/|[?&][sm]=/)
      await page.keyboard.press('Escape')
      await expect(page).toHaveURL(new RegExp(`${DEFECTS}$`))
      await leaveAndBack(page)
      await tabIn(page, IN_DEFECTS)
      expect.soft(await rowId(page), 'back: Tab enters at the row left').toBe(ids[3])
    })

    test(`Defects flat ${where}: x and Shift+X select from the row, Tab passes no checkbox`, async ({ page }) => {
      await openDefects(page)
      const ids = await rowIds(page)
      await tabIn(page, IN_DEFECTS)
      // the two suggestions and the mute stand by their age: the first two
      // rows a selection may hold
      const picks: number[] = []
      for (let i = 0; i < ids.length && picks.length < 3; i++) if (await box(page, ids[i]!).count()) picks.push(i)
      await times(page, 'ArrowDown', picks[0]!)
      await filterAtRest(page)
      await page.keyboard.press('x')
      await expect.soft(box(page, ids[picks[0]!]!), 'x checks the row under the focus').toBeChecked()
      await times(page, 'ArrowDown', picks[2]! - picks[0]!)
      await page.keyboard.press('Shift+X')
      for (const i of picks) await expect.soft(box(page, ids[i]!), `Shift+X takes the range: row ${i + 1}`).toBeChecked()
      await expect.soft(box(page, ids[picks[2]!]!), 'the box stays a checkbox').toBeEnabled()
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_DEFECTS), 'Tab from the row passes no checkbox').toBeNull()
      await page.keyboard.press('Shift+Tab')
      expect.soft((await focused(page, IN_DEFECTS))?.tag).toBe('button')
    })

    test(`Defects flat ${where}: Escape in the filter, then j at once, moves the walk`, async ({ page }) => {
      await openDefects(page)
      const ids = await rowIds(page)
      await tabIn(page, IN_DEFECTS)
      expect(await rowId(page), 'the walk stands on the first row').toBe(ids[0])
      // the registry's road into the filter; Escape leaves it (the input
      // blurs, the focus falls to the page) and the bar's editing state
      // lingers its 160 ms: the next letter is honoured inside that grace,
      // so no filterAtRest stands between the two presses
      await page.keyboard.press('/')
      await expect(page.getByTestId('filter-input')).toBeFocused()
      await page.keyboard.press('Escape')
      await page.keyboard.press('j')
      expect.soft(await rowId(page), 'j straight after Escape moves the walk').toBe(ids[1])
      await expect.soft(tree(page).locator(`[data-row-id="${ids[1]}"] .dopen`)).toBeFocused()
    })

    test(`Defects grouped ${where}: the heads open and close, the arrows stop at them, back enters at the group's head`, async ({ page }) => {
      await openDefects(page, '?group_by=status')
      await expect(head(page, 'new'), 'New starts closed').toHaveAttribute('aria-expanded', 'false')
      await tabIn(page, IN_DEFECTS)
      expect.soft(await at(page, IN_DEFECTS), 'Tab enters at the first head').toBe('Suggested')
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_DEFECTS), 'the next Tab leaves the list').toBeNull()
      await page.keyboard.press('Shift+Tab')

      await page.keyboard.press('ArrowRight')
      await expect.soft(head(page, 'suggested'), 'right on an open head stays open').toHaveAttribute('aria-expanded', 'true')
      await page.keyboard.press('ArrowLeft')
      await expect.soft(head(page, 'suggested'), 'left closes').toHaveAttribute('aria-expanded', 'false')
      await page.keyboard.press('ArrowLeft')
      await expect.soft(head(page, 'suggested'), 'left on a closed head stays closed').toHaveAttribute('aria-expanded', 'false')
      await page.keyboard.press('ArrowRight')
      await expect.soft(head(page, 'suggested'), 'right opens').toHaveAttribute('aria-expanded', 'true')
      expect.soft(await at(page, IN_DEFECTS), 'the head keeps the focus').toBe('Suggested')

      // two suggestions, then the closed New head, then Open: a head is
      // walked and no group opens on the way
      await times(page, 'ArrowDown', 3)
      expect.soft(await at(page, IN_DEFECTS), 'down: the closed head').toBe('New')
      await page.keyboard.press('ArrowDown')
      expect.soft(await at(page, IN_DEFECTS), 'and on past it').toBe('Open')
      await expect.soft(head(page, 'new'), 'the arrows open no group').toHaveAttribute('aria-expanded', 'false')
      await page.keyboard.press('ArrowDown')
      expect.soft(await rowId(page), "down: the group's first row").not.toBeNull()
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_DEFECTS), 'one stop with a row current').toBeNull()
      await page.keyboard.press('Shift+Tab')
      await page.keyboard.press('Home')
      expect.soft(await at(page, IN_DEFECTS), 'Home: the first head').toBe('Suggested')
      await page.keyboard.press('End')
      expect.soft(await at(page, IN_DEFECTS), 'End: the last head, closed').toBe('Muted')
    })

    test(`Defects grouped ${where}: j and k walk rows only and open a closed group on the way`, async ({ page }) => {
      await openDefects(page, '?group_by=status')
      await tabIn(page, IN_DEFECTS)
      await times(page, 'ArrowDown', 2)
      const last = await rowId(page)
      expect(last, "the Suggested group's last row").not.toBeNull()
      await filterAtRest(page)
      await page.keyboard.press('j')
      await expect.soft(head(page, 'new'), 'j opens the closed group').toHaveAttribute('aria-expanded', 'true')
      const first = await rowId(page)
      expect.soft(first, 'and lands on a row of it').not.toBeNull()
      expect.soft(await page.locator(`[data-row-id="${first}"]`).getAttribute('aria-level')).toBe('2')
      expect.soft(first).not.toBe(last)
      await page.keyboard.press('k')
      expect.soft(await rowId(page), 'k: back over the head').toBe(last)
      await expect.soft(head(page, 'new'), 'a group under k never closes').toHaveAttribute('aria-expanded', 'true')

      // from a head: the next row after it, its group opened
      await page.keyboard.press('End')
      expect(await at(page, IN_DEFECTS)).toBe('Muted')
      await page.keyboard.press('k')
      await expect.soft(head(page, 'closed'), 'k from a head opens the group above').toHaveAttribute('aria-expanded', 'true')
      expect.soft(await rowId(page), 'on its last row').not.toBeNull()
      await expect.soft(head(page, 'muted')).toHaveAttribute('aria-expanded', 'false')
      await page.keyboard.press('ArrowDown')
      expect.soft(await at(page, IN_DEFECTS)).toBe('Muted')
      await page.keyboard.press('j')
      await expect.soft(head(page, 'muted'), 'j from a closed head opens it').toHaveAttribute('aria-expanded', 'true')
      await expect.soft(page.locator(':focus').locator('xpath=ancestor::*[@data-mute]'), 'on its row').toHaveCount(1)

      // the row left stands in a group that comes back closed: its head
      await page.keyboard.press('Home')
      await times(page, 'ArrowDown', 3)
      expect(await at(page, IN_DEFECTS)).toBe('New')
      await page.keyboard.press('ArrowDown')
      expect(await rowId(page)).toBe(first)
      await leaveAndBack(page)
      await expect(head(page, 'new'), 'the groups come back as they start').toHaveAttribute('aria-expanded', 'false')
      await tabIn(page, IN_DEFECTS)
      expect.soft(await at(page, IN_DEFECTS), "back: Tab enters at its group's head").toBe('New')
    })
  })
}

// fix-reader-visible-defects R17/R18: a panel whose close has begun, the
// focus gone from it, holds no letter through its exit fade
for (const tier of TIERS) {
  const where = `@${tier.width}`
  const touch = tier.width === 390

  test.describe(`C13 ${where}`, () => {
    test.use({ viewport: tier, hasTouch: touch })

    test(`Defects ${where}: a tap outside the open filter picker, then j at once, moves the walk`, async ({ page }) => {
      await page.clock.install()
      await openDefects(page)
      const ids = await rowIds(page)
      await tabIn(page, IN_DEFECTS)
      expect(await rowId(page), 'the walk stands on the first row').toBe(ids[0])
      await page.getByTestId('filter-add').first().click()
      await expect(page.getByTestId('filter-picker-search')).toBeFocused()
      // the clock stands from here: the exit fade never ends under the letter
      await page.clock.pauseAt(await page.evaluate(() => Date.now() + 1_000))
      const outside = page.getByRole('heading', { level: 1 })
      if (touch) await outside.tap()
      else await outside.click()
      await page.keyboard.press('j')
      await expect(page.locator('.tor-pop-closing'), 'the letter landed inside the fade').toHaveCount(1)
      expect.soft(await rowId(page), 'j moves the walk').toBe(ids[1])
      await expect.soft(tree(page).locator(`[data-row-id="${ids[1]}"] .dopen`)).toBeFocused()
    })
  })
}

test.describe('J7 @1440 the table', () => {
  test.use({ viewport: TIERS[0]! })

  test("Defects as a table @1440: one stop a row, the current row's verb behind it, no checkbox", async ({ page }) => {
    await openDefects(page)
    await page.getByTestId('registry-menu').click()
    await page.getByRole('menuitem', { name: 'Show as table' }).click()
    const table = page.getByTestId('registry-table')
    await expect(table).toBeVisible()
    await expect(page.getByTestId('bulk-all'), 'select all shown stays a stop').not.toHaveAttribute('tabindex', '-1')
    const rows = table.locator('tbody tr')
    const verbs = await rows.evaluateAll((els) => els.map((e) => !!e.querySelector('button.verb')))
    await tabIn(page, IN_DEFECTS)
    const first = await rowId(page)
    expect.soft((await focused(page, IN_DEFECTS))?.tag).toBe('button')
    const stops = await tabThrough(page, IN_DEFECTS)
    expect.soft(stops.map((s) => s.tag), "the first row's stops").toEqual(verbs[0] ? ['button', 'button'] : ['button'])

    // a row with a verb: the title, then the verb, then out
    const withVerb = verbs.indexOf(true)
    expect(withVerb, 'a suggestion or a mute').toBeGreaterThanOrEqual(0)
    await page.keyboard.press('Shift+Tab')
    if (verbs[0]) await page.keyboard.press('Shift+Tab')
    expect.soft(await rowId(page)).toBe(first)
    await times(page, 'ArrowDown', withVerb)
    const two_ = await tabThrough(page, IN_DEFECTS)
    expect.soft(two_.map((s) => s.tag), 'the title and its verb').toEqual(['button', 'button'])
    await page.keyboard.press('Shift+Tab')
    await page.keyboard.press('ArrowDown')
    expect.soft(await rowId(page), 'the arrows walk from the verb too').not.toBeNull()
    await page.keyboard.press('End')
    await expect.soft(page.locator(':focus')).toBeInViewport()
    expect.soft(await rowId(page), 'End: the last row').toBe(await rows.last().getAttribute('data-row-id'))
    await page.keyboard.press('Home')
    expect.soft(await rowId(page), 'Home: the first row').toBe(first)
  })
})

for (const tier of TIERS) {
  const where = `@${tier.width}`

  test.describe(`J7a ${where}`, () => {
    test.use({ viewport: tier })

    test(`the report's Defects tab ${where}: Tab in, the current row's checkbox, which Space checks, out`, async ({ page }) => {
      await page.goto(`/projects/${DPROJECT}/testruns/${defectRun}/report#tab=defects`)
      await appReady(page)
      const list = page.locator(IN_TAB)
      await expect(list.locator('[data-row-id]')).toHaveCount(3)
      const ids = await list.locator('[data-row-id]').evaluateAll((els) => els.map((e) => e.getAttribute('data-row-id')!))
      await tabIn(page, IN_TAB)
      expect.soft((await focused(page, IN_TAB))?.tag, 'Tab enters at the title').toBe('button')
      expect.soft(await rowId(page)).toBe(ids[0])
      await page.keyboard.press('Tab')
      expect.soft((await focused(page, IN_TAB))?.tag, "then the row's checkbox").toBe('input[checkbox]')
      expect.soft(await rowId(page)).toBe(ids[0])
      await page.keyboard.press('Space')
      await expect.soft(box(page, ids[0]!), 'Space checks it').toBeChecked()
      await page.keyboard.press('Tab')
      expect.soft(await focused(page, IN_TAB), "no other row's checkbox is a stop: out").toBeNull()
      await page.keyboard.press('Shift+Tab')
      expect.soft((await focused(page, IN_TAB))?.tag, 'back: the checkbox').toBe('input[checkbox]')
      await page.keyboard.press('Shift+Tab')
      expect.soft((await focused(page, IN_TAB))?.tag, 'and the title').toBe('button')

      await page.keyboard.press('ArrowDown')
      expect.soft(await rowId(page), 'down').toBe(ids[1])
      await page.keyboard.press('End')
      expect.soft(await rowId(page), 'End').toBe(ids[2])
      await page.keyboard.press('ArrowDown')
      expect.soft(await rowId(page)).toBe(ids[2])
      await page.keyboard.press('Home')
      expect.soft(await rowId(page), 'Home').toBe(ids[0])
      await page.keyboard.press('ArrowRight')
      expect.soft(await rowId(page), 'left and right on a row do nothing').toBe(ids[0])
      await page.keyboard.press('ArrowDown')
      expect.soft((await tabThrough(page, IN_TAB)).map((s) => s.tag), 'the stops follow the current row').toEqual(['button', 'input[checkbox]'])
    })
  })
}

for (const query of ['', '?group_by=status']) {
  test(`J8: axe on the Defects tree${query ? ' grouped' : ''} finds nothing`, async ({ page }) => {
    await openDefects(page, query)
    const axe = await new AxeBuilder({ page }).include('[data-testid="registry-list"]').analyze()
    expect(axe.violations.map((v) => ({ id: v.id, targets: v.nodes.map((n) => n.target.join(' ')) }))).toEqual([])
  })
}

// ── the evidence pair, shot on request ───────────────────────────────────
//   TOR_SHOTS_DIR=<dir> TOR_SHOTS_SIDE=before|after TOR_SHOTS_COMMIT=<sha>
//   TOR_SHOTS_NOW=<epoch ms> ... --grep "lk keys pair"
// It asserts nothing: the base answers it too.

/** the focused control's ring and its contrast against what it stands on */
async function readRing(page: Page) {
  return page.evaluate(() => {
    const el = document.activeElement as HTMLElement
    const canvas = document.createElement('canvas').getContext('2d', { willReadFrequently: true })!
    const rgb = (color: string): number[] => {
      canvas.clearRect(0, 0, 1, 1)
      canvas.fillStyle = color
      canvas.fillRect(0, 0, 1, 1)
      return [...canvas.getImageData(0, 0, 1, 1).data]
    }
    const luminance = (c: number[]) => {
      const [r, g, b] = c.slice(0, 3).map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
    }
    const ratio = (a: number[], b: number[]) => {
      const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x)
      return Math.round(((hi! + 0.05) / (lo! + 0.05)) * 100) / 100
    }
    const behind = (node: HTMLElement | null): number[] => {
      for (; node; node = node.parentElement) {
        const c = rgb(getComputedStyle(node).backgroundColor)
        if (c[3]! > 250) return c
      }
      return [255, 255, 255, 255]
    }
    const style = getComputedStyle(el)
    const outlined = style.outlineStyle !== 'none' && parseFloat(style.outlineWidth) > 0
    const color = outlined ? style.outlineColor : (style.boxShadow.match(/(rgba?|oklch|oklab|color)\([^)]*\)[^,]*inset/)?.[0] ?? '')
    const box = el.getBoundingClientRect()
    return {
      element: el.tagName.toLowerCase(),
      name: (el.getAttribute('aria-label') || el.textContent || '').trim().replace(/\s+/g, ' ').slice(0, 60),
      focusVisible: el.matches(':focus-visible'),
      ring: outlined ? 'outline' : 'inset shadow',
      color,
      contrast: color ? ratio(rgb(color.replace(/\s+[\d.-]+px.*$|\s+inset$/g, '')), behind(outlined ? el.parentElement : el)) : null,
      box: [box.x, box.y, box.width, box.height].map(Math.round),
    }
  })
}

/** one shot of the page, repainted whole first: its file, its sha256 and
 *  what it read (axe at rest, the ring when focused). The SAME steps for
 *  every side and every evidence cell, so two shots differ by the build */
async function shoot(page: Page, dir: string, side: string, file: string, extra: Record<string, unknown>) {
  await page.evaluate(() => document.fonts.ready)
  await page.mouse.move(0, 0)
  await page.waitForTimeout(1200)
  // repainted whole: settled pixels keep a raster history that can
  // differ by a level or two between two builds of one screen
  await page.evaluate(async () => {
    const frame = () => new Promise(requestAnimationFrame)
    for (const filter of ['invert(1)', '']) {
      document.documentElement.style.filter = filter
      await frame()
      await frame()
    }
  })
  const png = await page.screenshot({
    path: join(dir, side, file),
    animations: 'disabled',
    caret: 'hide',
    // the build stamps differ between any two builds
    mask: ['[data-testid="nav-info-text"]', '[data-testid="about-ui-build"]', '.tor-live-dot'].map((s) => page.locator(s)),
  })
  return { file: `${side}/${file}`, sha256: createHash('sha256').update(png).digest('hex'), ...extra }
}

test('lk keys pair (evidence): each list at rest and with a row focused, three widths, two themes, the tab stops', async ({ browser }) => {
  const dir = process.env.TOR_SHOTS_DIR
  test.skip(!dir, 'the evidence pair is shot on request (TOR_SHOTS_DIR)')
  test.setTimeout(1_200_000)
  const side = process.env.TOR_SHOTS_SIDE ?? 'after'
  mkdirSync(join(dir!, side), { recursive: true })
  const shots: Array<Record<string, unknown>> = []
  const table: Array<Record<string, unknown>> = []

  const screens = [
    { name: 'runs', list: IN_RUNS, open: (p: Page) => openRuns(p), rows: ['row'] },
    {
      name: 'grouped',
      list: IN_GROUPED,
      open: async (p: Page) => {
        await openRuns(p, '?group_by=verdict')
        // the first group: its head stays the first stop on both sides
        await p.locator(IN_GROUPED).locator('button[aria-expanded]').first().click()
        await expect(p.getByRole('link', { name: ref(RUN_COUNT - 1), exact: true })).toBeVisible()
        // back to the top of the page: a blur alone leaves Tab starting at the toggle
        await p.evaluate(() => {
          const title = document.querySelector('h1')!
          title.tabIndex = -1
          title.focus()
          title.blur()
          title.removeAttribute('tabindex')
        })
      },
      rows: ['head', 'run'],
    },
    { name: 'cases', list: IN_CASES, open: (p: Page) => openCases(p), rows: ['row'] },
    { name: 'tree', list: IN_CASES, open: (p: Page) => openCases(p, true), rows: ['row'] },
  ]

  for (const width of [1440, 820, 390]) {
    for (const theme of ['light', 'dark'] as const) {
      const context = await browser.newContext({
        baseURL: BASE,
        viewport: { width, height: width === 390 ? 844 : 900 },
        hasTouch: width === 390,
        isMobile: width === 390,
        colorScheme: theme,
        reducedMotion: 'reduce',
      })
      const page = await context.newPage()
      await page.clock.setFixedTime(Number(process.env.TOR_SHOTS_NOW ?? Date.now()))
      for (const screen of screens) {
        const shootOne = async (state: string, extra: Record<string, unknown>) => {
          shots.push(await shoot(page, dir!, side, `${screen.name}-${width}-${theme}-${state}.png`, { state, ...extra }))
        }
        await screen.open(page)
        const axe = await new AxeBuilder({ page }).analyze()
        await shootOne('rest', {
          axe: axe.violations.map((v) => ({ id: v.id, impact: v.impact, targets: v.nodes.map((n) => n.target.join(' ')) })),
        })
        for (const row of screen.rows) {
          await screen.open(page)
          await tabIn(page, screen.list)
          if (row === 'run') {
            // the first run row of the open group, reached by Tab on both sides
            const walks = (await page.locator(screen.list).locator('[data-walk]').count()) > 0
            for (let i = 0; i < 6; i++) {
              if (await page.evaluate(() => !!document.activeElement!.closest('[data-testrun]'))) break
              await page.keyboard.press(walks ? 'ArrowDown' : 'Tab')
            }
          }
          await shootOne(row === 'run' ? 'focus-run' : 'focus', { ring: await readRing(page) })
        }
        if (theme === 'light') {
          await screen.open(page)
          const first = await tabIn(page, screen.list)
          const stops = await tabThrough(page, screen.list)
          await screen.open(page)
          const rows = await page.locator(screen.list).locator('.tor-list-row').count()
          await tabIn(page, screen.list)
          await page.keyboard.press('ArrowDown')
          table.push({
            screen: screen.name,
            width,
            firstStopAt: first,
            stopsInside: stops.length,
            capped: stops.length >= 160,
            rowsMounted: rows,
            arrowDownMoves: (await at(page, screen.list)) !== stops[0]?.text,
          })
        }
      }
      await context.close()
    }
  }
  writeFileSync(
    join(dir!, `manifest.${side}.json`),
    `${JSON.stringify({ side, commit: process.env.TOR_SHOTS_COMMIT ?? '', now: process.env.TOR_SHOTS_NOW ?? '', shots, table }, null, 2)}\n`,
  )
})

// ── Unassigned runs' link ring, shot on request (the lot 4 code review's
// F5): `RunListRow`'s link draws its ring inside in EVERY host, that lane's
// included, where its id part's overflow clipped the base's outer ring; the
// lane keeps its row, link and picker as three stops and is no list of the
// walk, so the pair does not shoot it. Below 1024 the lane is RunListRow's.
//   TOR_SHOTS_DIR=<dir> TOR_SHOTS_SIDE=before|after TOR_SHOTS_COMMIT=<sha>
//   TOR_SHOTS_NOW=<epoch ms> ... --grep "lk unassigned ring"
// It asserts nothing but where the focus stands; the base answers it too.
test("lk unassigned ring (evidence): Unassigned runs at rest and with a run's link focused, 820 and 390, two themes", async ({ browser }) => {
  const dir = process.env.TOR_SHOTS_DIR
  test.skip(!dir, 'the evidence is shot on request (TOR_SHOTS_DIR)')
  test.setTimeout(600_000)
  const side = process.env.TOR_SHOTS_SIDE ?? 'after'
  mkdirSync(join(dir!, side), { recursive: true })
  const shots: Array<Record<string, unknown>> = []
  const lane = '[data-testid="unassigned-rows"]'

  for (const width of [820, 390]) {
    for (const theme of ['light', 'dark'] as const) {
      const context = await browser.newContext({
        baseURL: BASE,
        viewport: { width, height: width === 390 ? 844 : 900 },
        hasTouch: width === 390,
        isMobile: width === 390,
        colorScheme: theme,
        reducedMotion: 'reduce',
      })
      const page = await context.newPage()
      await page.clock.setFixedTime(Number(process.env.TOR_SHOTS_NOW ?? Date.now()))
      await page.goto(`/projects/${PROJECT}/milestones?tab=unassigned`)
      await appReady(page)
      await expect(page.locator(lane).locator('li.tor-list-row').first()).toBeVisible()
      const file = `unassigned-${width}-${theme}`
      const axe = await new AxeBuilder({ page }).analyze()
      shots.push(
        await shoot(page, dir!, side, `${file}-rest.png`, {
          state: 'rest',
          width,
          theme,
          axe: axe.violations.map((v) => ({ id: v.id, impact: v.impact, targets: v.nodes.map((n) => n.target.join(' ')) })),
        }),
      )
      // a run's link, reached as a reader reaches it: Tab into the lane
      // stands on the row (three stops a row there), the next Tab on its link
      await tabIn(page, lane)
      await page.keyboard.press('Tab')
      expect.soft(await page.locator(':focus').evaluate((el) => el.tagName.toLowerCase()), "the next Tab: a run's link").toBe('a')
      shots.push(await shoot(page, dir!, side, `${file}-focus-link.png`, { state: 'focus-link', width, theme, ring: await readRing(page) }))
      await context.close()
    }
  }
  writeFileSync(
    join(dir!, `unassigned.${side}.json`),
    `${JSON.stringify({ side, commit: process.env.TOR_SHOTS_COMMIT ?? '', now: process.env.TOR_SHOTS_NOW ?? '', shots }, null, 2)}\n`,
  )
})

// ── the Defects evidence pair, shot on request (lot 5) ───────────────────
//   TOR_SHOTS_DIR=<dir> TOR_SHOTS_SIDE=before|after TOR_SHOTS_COMMIT=<sha>
//   TOR_SHOTS_NOW=<epoch ms> ... --grep "lk defects pair"
// It asserts nothing: the base answers it too. A focused shot reaches its
// control the way its side has: by Tab, and past a group's head by the down
// arrow where the list walks (there the head is the list's one stop).

/** Tab into the list, then on until the focus stands on `target` */
async function tabTo(page: Page, list: string, target: string) {
  await tabIn(page, list)
  const walks = (await page.locator(list).locator('[data-walk]').count()) > 0
  for (let i = 0; i < 8; i++) {
    const at = await page.evaluate(
      (s) => ({ there: !!document.activeElement?.matches(s), head: !!document.activeElement?.matches('.ghead-toggle') }),
      target,
    )
    if (at.there) return true
    await page.keyboard.press(walks && at.head ? 'ArrowDown' : 'Tab')
  }
  return false
}

test('lk defects pair (evidence): each Defects list at rest and with a control focused, three widths, two themes, the tab stops', async ({ browser }) => {
  const dir = process.env.TOR_SHOTS_DIR
  test.skip(!dir, 'the evidence pair is shot on request (TOR_SHOTS_DIR)')
  test.setTimeout(1_200_000)
  const side = process.env.TOR_SHOTS_SIDE ?? 'after'
  mkdirSync(join(dir!, side), { recursive: true })
  const shots: Array<Record<string, unknown>> = []
  const table: Array<Record<string, unknown>> = []

  const tab = async (page: Page) => {
    await page.goto(`/projects/${DPROJECT}/testruns/${defectRun}/report#tab=defects`)
    await appReady(page)
    await expect(page.locator(IN_TAB).locator('[data-row-id]')).toHaveCount(3)
  }
  const title = 'button.dopen'
  const checkbox = 'input[type="checkbox"]'
  const screens = [
    { name: 'flat', list: IN_DEFECTS, open: (p: Page) => openDefects(p), targets: { title } },
    { name: 'grouped', list: IN_DEFECTS, open: (p: Page) => openDefects(p, '?group_by=status'), targets: { head: '.ghead-toggle', title } },
    { name: 'report-tab', list: IN_TAB, open: tab, targets: { title, checkbox } },
    {
      name: 'table',
      list: IN_DEFECTS,
      only: 1440,
      open: async (p: Page) => {
        await openDefects(p)
        await p.getByTestId('registry-menu').click()
        await p.getByRole('menuitem', { name: 'Show as table' }).click()
        await expect(p.getByTestId('registry-table').locator('tbody tr')).toHaveCount(DEFECT_ROWS)
        // the pick is not kept across a load: once the menu is gone and has
        // handed its focus back, Tab starts at the top of the page again
        await expect(p.getByRole('menuitem')).toHaveCount(0)
        await p.waitForTimeout(400)
        await p.evaluate(() => {
          document.body.tabIndex = -1
          document.body.focus()
          document.body.blur()
          document.body.removeAttribute('tabindex')
        })
      },
      targets: { title },
    },
  ]

  for (const width of [1440, 820, 390]) {
    for (const theme of ['light', 'dark'] as const) {
      const context = await browser.newContext({
        baseURL: BASE,
        viewport: { width, height: width === 390 ? 844 : 900 },
        hasTouch: width === 390,
        isMobile: width === 390,
        colorScheme: theme,
        reducedMotion: 'reduce',
      })
      const page = await context.newPage()
      await page.clock.setFixedTime(Number(process.env.TOR_SHOTS_NOW ?? Date.now()))
      for (const screen of screens) {
        if (screen.only && screen.only !== width) continue
        const shootOne = async (state: string, extra: Record<string, unknown>) => {
          shots.push(await shoot(page, dir!, side, `${screen.name}-${width}-${theme}-${state}.png`, { state, ...extra }))
        }
        await screen.open(page)
        const axe = await new AxeBuilder({ page }).analyze()
        await shootOne('rest', {
          axe: axe.violations.map((v) => ({ id: v.id, impact: v.impact, targets: v.nodes.map((n) => n.target.join(' ')) })),
        })
        for (const [state, target] of Object.entries(screen.targets)) {
          await screen.open(page)
          const reached = await tabTo(page, screen.list, target!)
          await shootOne(`focus-${state}`, { reached, ring: await readRing(page) })
        }
        if (theme === 'light') {
          await screen.open(page)
          const first = await tabIn(page, screen.list)
          const stops = await tabThrough(page, screen.list)
          await screen.open(page)
          await tabIn(page, screen.list)
          const from = await rowId(page)
          await page.keyboard.press('ArrowDown')
          table.push({
            screen: screen.name,
            width,
            firstStopAt: first,
            stopsInside: stops.length,
            capped: stops.length >= 160,
            firstStops: stops.slice(0, 4).map((s) => `${s.tag} ${s.text.slice(0, 40)}`),
            arrowDownMoves: (await rowId(page)) !== from,
          })
        }
      }
      await context.close()
    }
  }
  writeFileSync(
    join(dir!, `manifest.${side}.json`),
    `${JSON.stringify({ side, commit: process.env.TOR_SHOTS_COMMIT ?? '', now: process.env.TOR_SHOTS_NOW ?? '', shots, table }, null, 2)}\n`,
  )
})

// fix-reader-visible-defects lot 3 (A18, the cheap form): the screens the two
// keys reach, by ONE recipe for both sides. It asserts nothing (C12 and C13
// do): each shot records the address, the pane's scroll and the walk's row.
test('lk two keys pair (evidence): Space on a wide grouped run, the Defects walk after a panel closes, two themes', async ({ browser }) => {
  const dir = process.env.TOR_SHOTS_DIR
  test.skip(!dir, 'the evidence pair is shot on request (TOR_SHOTS_DIR)')
  test.setTimeout(600_000)
  const side = process.env.TOR_SHOTS_SIDE ?? 'after'
  const now = Number(process.env.TOR_SHOTS_NOW ?? Date.now())
  mkdirSync(join(dir!, side), { recursive: true })
  const shots: Array<Record<string, unknown>> = []

  for (const theme of ['light', 'dark'] as const) {
    const contextFor = (width: number, height: number) =>
      browser.newContext({ baseURL: BASE, viewport: { width, height }, hasTouch: width === 390, isMobile: width === 390, colorScheme: theme, reducedMotion: 'reduce' })

    // the wide grouped row, opened by each key
    for (const press of ['Space', 'Enter']) {
      const context = await contextFor(1440, 500)
      const page = await context.newPage()
      await page.clock.setFixedTime(now)
      await openRuns(page, '?group_by=verdict')
      await page.locator(IN_GROUPED).locator('button[aria-expanded]').first().click()
      await page.getByRole('link', { name: ref(RUN_COUNT - 1), exact: true }).focus()
      await page.keyboard.press(press)
      await appReady(page)
      await page.waitForTimeout(1_500)
      shots.push(
        await shoot(page, dir!, side, `grouped-${press.toLowerCase()}-1440-${theme}.png`, {
          address: page.url().replace(BASE, ''),
          scrolled: await page.locator('main.content').evaluate((el) => el.scrollTop),
        }),
      )
      await context.close()
    }

    // the panel road: a letter at once after the picker's close begins, the
    // focus gone from it (a tap outside) and still in it (Escape)
    for (const width of [1440, 390]) {
      for (const road of ['outside', 'escape']) {
        const context = await contextFor(width, width === 390 ? 844 : 900)
        const page = await context.newPage()
        await page.clock.install({ time: now })
        await openDefects(page)
        await tabIn(page, IN_DEFECTS)
        await page.getByTestId('filter-add').first().click()
        await expect(page.getByTestId('filter-picker-search')).toBeFocused()
        await page.clock.pauseAt(now + 60_000)
        const outside = page.getByRole('heading', { level: 1 })
        if (road === 'escape') await page.keyboard.press('Escape')
        else if (width === 390) await outside.tap()
        else await outside.click()
        await page.keyboard.press('j')
        await page.clock.resume()
        await expect(page.locator('.tor-pop')).toHaveCount(0)
        const walk = await rowId(page)
        shots.push(await shoot(page, dir!, side, `defects-${road}-j-${width}-${theme}.png`, { walkRow: walk }))
        await context.close()
      }
    }
  }
  for (const s of shots) console.log(`shot ${side}@${process.env.TOR_SHOTS_COMMIT ?? ''} ${JSON.stringify(s)}`)
  writeFileSync(
    join(dir!, `manifest.two-keys.${side}.json`),
    `${JSON.stringify({ side, commit: process.env.TOR_SHOTS_COMMIT ?? '', now, shots }, null, 2)}\n`,
  )
})
