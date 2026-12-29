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
 *
 * The world is this file's own project, seeded here once (idempotent): enough
 * runs and test cases that neither windowed list mounts them all, a verdict
 * group past the 50 rows one read brings, and runs with and without one
 * property. Its id sorts after every other project's, so no other journey's
 * rail moves. The `lk keys pair` cell shoots the evidence pair on request.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { test, expect, appReady } from './helpers'
import type { APIRequestContext, BrowserContext, Page, Route } from '@playwright/test'

const PROJECT = 'zz-listkeys'
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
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

test.beforeAll(async ({ playwright }) => {
  test.setTimeout(240_000)
  const api = await playwright.request.newContext({ baseURL: BASE })
  await seed(api)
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
