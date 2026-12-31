/**
 * phone-lists (openspec simplify-phone-lists): the three lists on a phone.
 * What only a real layout can say: the Test runs head on one row (R1), the
 * one shared row for Sort, Group by and the quick filters (R2, R3), the run
 * row of three lines at most (R4) and Unassigned runs as run rows (R5). The
 * pins P1 to P15 of the change's design are named on the cells that hold
 * them.
 *
 * THE EVIDENCE PAIR (A18). The same cells are the recipe: with PL_SHOTS set
 * every state is shot BEFORE its assertion, and a line lands in
 * <PL_SHOTS>/manifest.jsonl with the side (PL_SIDE), the commit (PL_COMMIT),
 * the shot's sha256 and the measured boxes. Both sides run over one world:
 * the clock is fixed from the world's own newest run, so a shot that must
 * not differ is equal byte for byte.
 *
 * The states a seed does not hold are staged by the browser's own routes
 * (an empty list, saved quick filters, counts in the thousands): nothing is
 * written for them. The one write is P15's assignment, reset through the API.
 */
import { appendFileSync, mkdirSync, readFileSync } from 'node:fs'
import { createHash } from 'node:crypto'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, Browser, Locator, Page, Route } from '@playwright/test'
import { test, expect, appReady, collectFetchFailures } from './helpers'

const BASE = () => process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const RUNS = '/projects/demo/testruns'
const CASES = '/projects/demo/testcases'
const DEFECTS = '/projects/demo/defects'
const MILESTONES = '/projects/demo/milestones'
const UNASSIGNED = `${MILESTONES}?tab=unassigned`

const SHOTS = process.env.PL_SHOTS ?? ''
const SIDE = process.env.PL_SIDE ?? ''
const COMMIT = process.env.PL_COMMIT ?? ''

type Theme = 'light' | 'dark'
interface Size {
  w: number
  h: number
  touch: boolean
}
const PHONE: Size = { w: 390, h: 844, touch: true }
const SMALL: Size = { w: 360, h: 780, touch: true }
const TABLET: Size = { w: 820, h: 1180, touch: true }
const DESK: Size = { w: 1024, h: 768, touch: false }
const WIDE: Size = { w: 1440, h: 900, touch: false }

// ── the clock ────────────────────────────────────────────────────────

let fixedNow = 0

/** five minutes after the newest run of the demo project: the same value on
 *  both sides of the pair, for they read one world */
async function worldNow(request: APIRequestContext): Promise<number> {
  if (fixedNow) return fixedNow
  const res = await request.get('/api/v1/projects/demo/testruns?limit=50&order=created:desc')
  const body = (await res.json()) as { data: { createdAt: number }[] }
  fixedNow = Math.max(...body.data.map((r) => r.createdAt)) + 5 * 60_000
  return fixedNow
}

// ── the page ─────────────────────────────────────────────────────────

interface Opened {
  page: Page
  failures: string[]
  close: () => Promise<void>
}

/** `frozen` holds the clock for the shots; a cell that reads what a press
 *  does runs the clock */
async function open(browser: Browser, request: APIRequestContext, size: Size, theme: Theme = 'light', frozen = true): Promise<Opened> {
  const context = await browser.newContext({
    baseURL: BASE(),
    viewport: { width: size.w, height: size.h },
    hasTouch: size.touch,
    isMobile: size.touch,
    colorScheme: theme,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  if (frozen) await page.clock.setFixedTime(await worldNow(request))
  const failures = collectFetchFailures(page)
  return { page, failures, close: () => context.close() }
}

async function go(page: Page, path: string, ready: string): Promise<void> {
  await page.goto(path)
  await appReady(page)
  await expect(page.locator(ready).first()).toBeVisible()
  await settle(page)
}

/** the fonts loaded and two frames painted with nothing still animating */
async function settle(page: Page): Promise<void> {
  await page.evaluate(async () => {
    await document.fonts.ready
  })
  await page.waitForTimeout(450)
}

async function shot(page: Page, name: string, measured: Record<string, unknown> = {}): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  const file = `${SHOTS}/${name}.png`
  // the sidebar's build stamp differs between any two builds of the pair
  await page.screenshot({ path: file, animations: 'disabled', caret: 'hide', style: '.nav-info-text { visibility: hidden }' })
  const sha256 = createHash('sha256').update(readFileSync(file)).digest('hex')
  const axe = await new AxeBuilder({ page }).analyze()
  const violations = axe.violations.map((v) => `${v.impact} ${v.id} x${v.nodes.length}`)
  appendFileSync(`${SHOTS}/manifest.jsonl`, `${JSON.stringify({ side: SIDE, commit: COMMIT, shot: `${name}.png`, sha256, measured, axe: violations })}\n`)
  console.log(`shot ${SIDE}@${COMMIT} ${name}.png ${sha256} ${JSON.stringify(measured)}`)
}

/** a finding named in `logged`, whole, is reported and not gated */
async function axeZero(page: Page, cell: string, logged: string[] = []): Promise<void> {
  const res = await new AxeBuilder({ page }).analyze()
  const found = res.violations.map((v) => `${v.impact} ${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)
  for (const f of found.filter((f) => logged.includes(f))) console.log(`axe(logged, not gated) ${cell}: ${f}`)
  expect.soft(found.filter((f) => !logged.includes(f)), `${cell}: axe reads zero`).toEqual([])
}

// ── the staged worlds ────────────────────────────────────────────────

const RUNS_API = /\/api\/v1\/projects\/demo\/testruns\?/

async function stageEmpty(page: Page): Promise<void> {
  await page.route(RUNS_API, (route) => route.fulfill({ json: { data: [], page: { total: 0, limit: 50 } } }))
}

/** every run with 4,000 results in four statuses and 548 new failures */
async function stageLarge(page: Page): Promise<void> {
  await page.route(RUNS_API, async (route: Route) => {
    const response = await route.fetch()
    const body = (await response.json()) as { data: Record<string, unknown>[] }
    for (const run of body.data) {
      if ('group' in run) continue
      run.title = 'Synthetic scale fixture (4000 results) run 10/10'
      run.verdict = 'failed'
      run.counters = { ...(run.counters as object), total: 4000, failed: 297, broken: 251, passed: 3332, skipped: 120, unknown: 0, flaky: 0, newFails: 548 }
    }
    await route.fulfill({ response, json: body })
  })
}

/** two saved quick filters of the viewer's own */
async function stageQuickFilters(page: Page): Promise<void> {
  const chip = (id: string, name: string, filter: string) => ({ id, projectId: 'demo', name, filter, favorite: true, scope: 'personal' })
  await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) =>
    route.fulfill({
      json: {
        data: [chip('flt_a', 'Failing on the main lane', 'verdict==failed'), chip('flt_b', 'Passing release candidates', 'verdict==passed')],
      },
    }),
  )
}

// ── the measures ─────────────────────────────────────────────────────

interface Box {
  x: number
  y: number
  w: number
  h: number
  r: number
  b: number
}

async function box(target: Locator): Promise<Box> {
  return target.evaluate((el) => {
    const r = el.getBoundingClientRect()
    const n = (v: number) => Math.round(v * 10) / 10
    return { x: n(r.left), y: n(r.top), w: n(r.width), h: n(r.height), r: n(r.right), b: n(r.bottom) }
  })
}

async function headBoxes(page: Page) {
  const header = page.locator('header.tor-page-header').first()
  const actions = header.locator('.tor-page-header-actions')
  return {
    header: await box(header),
    title: await box(header.locator('h1')),
    titleCut: await header.locator('h1').evaluate((el) => el.scrollWidth - el.clientWidth > 1),
    count: (await header.getByTestId('tor-page-header-count').count()) ? await box(header.getByTestId('tor-page-header-count')) : null,
    actions: (await actions.count()) ? await box(actions) : null,
  }
}

/** the whole document and the pane's own scroller keep the page's width */
async function sideways(page: Page): Promise<number> {
  return page.evaluate(() => {
    let over = document.documentElement.scrollWidth - window.innerWidth
    const main = document.querySelector<HTMLElement>('main')
    if (main) over = Math.max(over, main.scrollWidth - main.clientWidth)
    return over
  })
}

/** each run row read by its parts: the lines are the parts' own centres */
async function rowShapes(page: Page, list: string) {
  return page.locator(`${list} > li.tor-list-row[data-testrun]`).evaluateAll((els) =>
    els.map((el) => {
      const row = el.getBoundingClientRect()
      const rects = (sel: string) => {
        const n = el.querySelector<HTMLElement>(sel)
        return n && n.getClientRects().length ? n.getBoundingClientRect() : null
      }
      const chips = el.querySelector<HTMLElement>('.run-triage')
      // the totals one by one: a bar that wraps inside its own box is two
      // lines, and a box that hides an overflow at its START is no overflow
      // to scrollWidth
      const totals = [...el.querySelectorAll<HTMLElement>('.rl-pair .tsc, .rl-pair .none, .rl-pair .flaky')].map((n) => n.getBoundingClientRect())
      const parts = [
        rects('.tor-list-row-status'),
        rects('.tor-list-row-meta'),
        rects('.tor-list-row-title'),
        chips && chips.childElementCount ? rects('.run-triage') : null,
        ...totals,
        rects('.rl-rate'),
        rects('.tor-list-row-actions'),
      ].filter((p): p is DOMRect => !!p)
      const lines: { top: number; bottom: number }[] = []
      for (const p of [...parts].sort((a, b) => a.top + a.height / 2 - (b.top + b.height / 2))) {
        const centre = p.top + p.height / 2
        const last = lines[lines.length - 1]
        if (last && centre < last.bottom) {
          last.top = Math.min(last.top, p.top)
          last.bottom = Math.max(last.bottom, p.bottom)
        } else lines.push({ top: p.top, bottom: p.bottom })
      }
      const rate = rects('.rl-rate')
      const title = el.querySelector<HTMLElement>('.tor-list-row-title')
      return {
        ref: el.querySelector('.ref')?.textContent?.trim() ?? '',
        h: Math.round(row.height),
        lines: lines.length,
        control: !!rects('.tor-list-row-actions'),
        rateOff: !totals.length || !rate || totals.some((t) => Math.abs(t.top + t.height / 2 - (rate.top + rate.height / 2)) > t.height / 2),
        titleShort: title ? title.getBoundingClientRect().width < parseFloat(getComputedStyle(title).flexBasis) - 0.5 : false,
        emptyChips: !!chips && !chips.childElementCount && chips.getClientRects().length > 0,
        over: Math.max(el.scrollWidth - el.clientWidth, ...totals.map((t) => Math.round(Math.max(row.left - t.left, t.right - row.right)))),
      }
    }),
  )
}

/** `most` is three; a row that carries its host's control may take one
 *  line more (R5) */
async function expectThreeLines(page: Page, list: string, cell: string, most = 3): Promise<void> {
  const shapes = await rowShapes(page, list)
  expect(shapes.length, `${cell}: run rows render`).toBeGreaterThan(0)
  const say = (f: (s: (typeof shapes)[number]) => boolean) => shapes.filter(f).map((s) => `${s.ref} (${s.lines} lines, ${s.h}px)`)
  expect.soft(say((s) => s.lines > most), `${cell}: P11: no run row over ${most} lines`).toEqual([])
  expect.soft(say((s) => s.rateOff), `${cell}: P11: the rate is on its totals' line`).toEqual([])
  expect.soft(say((s) => s.titleShort), `${cell}: P11: the title at or above its minimum`).toEqual([])
  expect.soft(say((s) => s.emptyChips), `${cell}: P11: a run without chips keeps no place for them`).toEqual([])
  expect.soft(say((s) => s.over > 1), `${cell}: P11: no row overflows its width`).toEqual([])
}

/** the chips stand beside the title: they share its line wherever the pair,
 *  the title's minimum and the chips fit the row's width */
async function expectChipsBesideTitle(page: Page, cell: string): Promise<void> {
  const apart = await page.locator('li.tor-list-row[data-testrun]').evaluateAll((els) =>
    els
      .filter((el) => {
        const title = el.querySelector<HTMLElement>('.tor-list-row-title')
        const chips = el.querySelector<HTMLElement>('.run-triage')
        if (!title || !chips || !chips.childElementCount) return false
        const t = title.getBoundingClientRect()
        const c = chips.getBoundingClientRect()
        const line = title.parentElement!.getBoundingClientRect()
        const fits = parseFloat(getComputedStyle(title).flexBasis) + 6 + c.width <= line.width
        return fits && Math.abs(t.top + t.height / 2 - (c.top + c.height / 2)) > t.height / 2 + 2
      })
      .map((el) => el.querySelector('.ref')?.textContent?.trim() ?? ''),
  )
  expect.soft(apart, `${cell}: P11: the chips stand beside the title`).toEqual([])
}

/** the parts of a row in DOM order and by x, on one line */
async function expectRowOrder(page: Page, testids: string[], cell: string): Promise<void> {
  const read = await page.evaluate((ids) => {
    const els = ids.map((id) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`))
    return els.map((el, i) => {
      if (!el) return null
      const r = el.getBoundingClientRect()
      const before = i > 0 && els[i - 1] ? !!(els[i - 1]!.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) : true
      return { x: Math.round(r.left), mid: Math.round(r.top + r.height / 2), before }
    })
  }, testids)
  expect.soft(read.map((r, i) => (r ? '' : testids[i])).filter(Boolean), `${cell}: P6: every part stands in the page`).toEqual([])
  const found = read.filter((r): r is NonNullable<typeof r> => !!r)
  expect.soft(found.every((r) => r.before), `${cell}: P6: DOM order is ${testids.join(', ')}`).toBe(true)
  const xs = found.map((r) => r.x)
  expect.soft(xs, `${cell}: P6: each stands right of the one before it (${xs.join(', ')})`).toEqual([...xs].sort((a, b) => a - b))
  const mids = found.map((r) => r.mid)
  expect.soft(Math.max(...mids) - Math.min(...mids), `${cell}: P6: one line (${mids.join(', ')})`).toBeLessThanOrEqual(2)
}

/** the row opens at its start: nothing that arrives late scrolls it */
async function expectAtStart(page: Page, cell: string): Promise<void> {
  expect.soft(await scroller(page).evaluate((el) => el.scrollLeft), `${cell}: P6: the row opens at its start`).toBe(0)
}

/** the room a part of the row has on each side, inside the row's fades
 *  (24px on a side that holds more): under zero, it is cut */
async function fadeRoom(page: Page, testid: string): Promise<{ left: number; right: number }> {
  return scroller(page).evaluate((el, id) => {
    const row = el.getBoundingClientRect()
    const part = el.querySelector(`[data-testid="${id}"]`)!.getBoundingClientRect()
    const fade = el.getAttribute('data-scroll') ?? 'none'
    const left = row.left + (fade === 'end' || fade === 'middle' ? 24 : 0)
    const right = row.right - (fade === 'start' || fade === 'middle' ? 24 : 0)
    return { left: part.left - left, right: right - part.right }
  }, testid)
}

/** a part of the row stands whole between the row's fades */
async function expectClearOfFade(page: Page, testid: string, cell: string): Promise<void> {
  const at = await fadeRoom(page, testid)
  expect.soft(at.left, `${cell}: ${testid} is clear of the left fade`).toBeGreaterThanOrEqual(-1)
  expect.soft(at.right, `${cell}: ${testid} is clear of the right fade`).toBeGreaterThanOrEqual(-1)
}

/** Tab from the first control walks the row in the given order */
async function expectTabOrder(page: Page, first: Locator, testids: string[], cell: string): Promise<void> {
  await first.focus()
  const seen: string[] = []
  for (let i = 0; i < 14; i++) {
    const id = await page.evaluate(() => document.activeElement?.closest('[data-testid]')?.getAttribute('data-testid') ?? '')
    const hit = testids.find((t) => id === t || id.startsWith(`${t}-`))
    if (hit && seen[seen.length - 1] !== hit) seen.push(hit)
    await page.keyboard.press('Tab')
  }
  expect.soft(seen, `${cell}: P6: Tab follows the row`).toEqual(testids)
}

/** the effective hit box: walk out from the centre while the point resolves
 *  to the control */
async function hitBox(target: Locator): Promise<{ w: number; h: number; x0: number; x1: number; y0: number; y1: number }> {
  return target.evaluate((el) => {
    el.scrollIntoView({ block: 'center', inline: 'nearest' })
    const r = el.getBoundingClientRect()
    const cx = Math.round(r.left + r.width / 2)
    const cy = Math.round(r.top + r.height / 2)
    const inside = (x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    const walk = (dx: number, dy: number) => {
      let n = 0
      while (n < 80 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
      return n
    }
    if (!inside(cx, cy)) return { w: 0, h: 0, x0: cx, x1: cx, y0: cy, y1: cy }
    const [l, rt, u, d] = [walk(-1, 0), walk(1, 0), walk(0, -1), walk(0, 1)]
    return { w: l + rt + 1, h: u + d + 1, x0: cx - l, x1: cx + rt, y0: cy - u, y1: cy + d }
  })
}

const firstTop = async (page: Page, row: string): Promise<number> => (await box(page.locator(row).first())).y
const RUN_ROW = 'ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]'
const CASE_ROW = '[data-testid="cases-list"] .crow, [data-testid="cases-tree"] .crow'
const DEFECT_ROW = '[data-testid="registry-list"] .tor-list-row'
const LANE_ROW = '[data-testid="unassigned-lane"] li.tor-list-row, [data-testid="unassigned-lane"] tbody tr'
const LANE_TRIGGER = '[data-testid^="unassigned-run_"] [data-testid="milestone-trigger"]'

const scroller = (page: Page) => page.getByTestId('list-quick-row')

async function expandGroups(page: Page): Promise<void> {
  for (let i = 0; i < 6; i++) {
    if (await page.locator('[data-testrun]').count()) return
    await page.locator('[data-testid^="group-toggle-"][aria-expanded="false"]').first().click()
    await page.waitForTimeout(400)
  }
}

// ── Test runs ────────────────────────────────────────────────────────

test.describe('phone-lists: Test runs', () => {
  const LOOKS: [Size, Theme][] = [[PHONE, 'light'], [PHONE, 'dark'], [SMALL, 'light'], [TABLET, 'light']]

  for (const [size, theme] of LOOKS) {
    test(`plain at ${size.w} ${theme} (P1, P5, P6, P11)`, async ({ browser, request }) => {
      const { page, failures, close } = await open(browser, request, size, theme)
      await go(page, RUNS, RUN_ROW)
      const cell = `runs ${size.w} ${theme}`
      const head = await headBoxes(page)
      const top = await firstTop(page, RUN_ROW)
      await shot(page, `runs-plain-${size.w}-${theme}`, { head, top, rows: (await rowShapes(page, 'ul[data-testid="testrun-rows"]')).map((s) => s.h) })
      const a = head.actions!
      expect.soft(a.y < head.title.b && a.b > head.title.y, `${cell}: P1: the actions share the title's line (${JSON.stringify([head.title, a])})`).toBe(true)
      expect.soft(Math.abs(a.r - head.header.r), `${cell}: P1: the actions end on the header's edge`).toBeLessThanOrEqual(1)
      expect.soft(head.titleCut, `${cell}: P1: the title reads whole`).toBe(false)
      expect.soft(head.count!.y, `${cell}: P1: the count stands under both`).toBeGreaterThanOrEqual(Math.max(head.title.b, a.b) - 1)
      expect.soft(Math.abs(head.count!.x - head.header.x), `${cell}: P1: the count starts the line`).toBeLessThanOrEqual(1)
      if (size.w <= 390) expect.soft(top, `${cell}: P5: the first test run`).toBeLessThanOrEqual(250)
      await expectRowOrder(page, ['testrun-sort-trigger', 'group-by'], cell)
      await expectAtStart(page, cell)
      await expectThreeLines(page, 'ul[data-testid="testrun-rows"]', cell)
      await expectChipsBesideTitle(page, cell)
      if (size.w === 390) await axeZero(page, cell)
      expect(failures, `${cell}: zero failed fetches`).toEqual([])
      await close()
    })

    test(`two levels at ${size.w} ${theme} (P9, P12)`, async ({ browser, request }) => {
      const { page, failures, close } = await open(browser, request, size, theme)
      await go(page, `${RUNS}?group_by=verdict%2Clifecycle`, '[data-testid="grouped-rows"]')
      const cell = `runs grouped ${size.w} ${theme}`
      await shot(page, `runs-grouped-${size.w}-${theme}`, { head: await headBoxes(page) })
      await expect.soft(page.getByTestId('testrun-sort-trigger'), `${cell}: P9: no Sort under a grouping`).toHaveCount(0)
      await expect.soft(page.getByTestId('group-by-1'), `${cell}: two levels stand`).toBeVisible()
      await expandGroups(page)
      await shot(page, `runs-grouped-open-${size.w}-${theme}`)
      await expectThreeLines(page, 'ul[data-testid="grouped-rows"]', `${cell}: P12`)
      expect(failures, `${cell}: zero failed fetches`).toEqual([])
      await close()
    })
  }

  for (const theme of ['light', 'dark'] as const) {
    test(`empty at 390 ${theme}: Sort and Group by stand (P9)`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, PHONE, theme)
      await stageEmpty(page)
      await go(page, RUNS, '[data-testid="testruns-empty-upload"]')
      await shot(page, `runs-empty-390-${theme}`)
      await expect.soft(page.getByTestId('testrun-sort-trigger'), `empty ${theme}: P9: Sort stands`).toBeVisible()
      await expect(page.getByTestId('group-by')).toBeVisible()
      await close()
    })

    for (const [key, filter, ready] of [
      ['refused', 'verdict==broken', '.state .state-title'],
      ['nomatch', 'title==no-such-run', 'text=No test runs match this filter'],
    ] as const) {
      test(`${key} filter at 390 ${theme}: Sort and Group by stand (P9)`, async ({ browser, request }) => {
        const { page, close } = await open(browser, request, PHONE, theme)
        await go(page, `${RUNS}?filter=${encodeURIComponent(filter)}`, ready)
        await shot(page, `runs-${key}-390-${theme}`)
        await expect.soft(page.getByTestId('testrun-sort-trigger'), `${key} ${theme}: P9: Sort stands`).toBeVisible()
        await expect(page.getByTestId('group-by')).toBeVisible()
        await close()
      })
    }
  }

  for (const [size, theme] of [[PHONE, 'light'], [PHONE, 'dark'], [SMALL, 'light']] as [Size, Theme][]) {
    test(`4,000 results at ${size.w} ${theme} (P11)`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, size, theme)
      await stageLarge(page)
      await go(page, RUNS, RUN_ROW)
      const cell = `runs large ${size.w} ${theme}`
      await shot(page, `runs-large-${size.w}-${theme}`, { rows: (await rowShapes(page, 'ul[data-testid="testrun-rows"]')).map((s) => s.h) })
      await expectThreeLines(page, 'ul[data-testid="testrun-rows"]', cell)
      await expectChipsBesideTitle(page, cell)
      await close()
    })
  }

  // the widths between the two named ones are where a row's line ends
  // between the bar and its rate
  test('the rate never leaves its totals at any width from 360 to 440 (P11)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, SMALL)
    await go(page, RUNS, RUN_ROW)
    const split: string[] = []
    for (let w = 360; w <= 440; w += 4) {
      await page.setViewportSize({ width: w, height: SMALL.h })
      await page.waitForTimeout(120)
      for (const s of await rowShapes(page, 'ul[data-testid="testrun-rows"]')) if (s.rateOff) split.push(`${s.ref}@${w}`)
    }
    expect.soft(split, 'P11: the totals and the rate wrap together').toEqual([])
    await close()
  })

  for (const [size, levels] of [[PHONE, 'verdict'], [SMALL, 'verdict%2Clifecycle']] as [Size, string][]) {
    test(`a grouped list obeys the three lines with 4,000 results at ${size.w} (P12)`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, size)
      await stageLarge(page)
      await go(page, `${RUNS}?group_by=${levels}`, '[data-testid="grouped-rows"]')
      await expandGroups(page)
      await expectThreeLines(page, 'ul[data-testid="grouped-rows"]', `runs grouped large ${size.w}: P12`)
      await expectChipsBesideTitle(page, `runs grouped large ${size.w}: P12`)
      await close()
    })
  }

  test('the row in order, and Tab follows it (P6)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE)
    await stageQuickFilters(page)
    await go(page, RUNS, RUN_ROW)
    await expectRowOrder(page, ['testrun-sort-trigger', 'group-by', 'tor-quick-chips'], 'runs 390')
    await expectTabOrder(page, page.getByTestId('testrun-sort-trigger'), ['testrun-sort-trigger', 'group-by', 'quick-chip'], 'runs 390')
    await close()
  })

  test('the head from 1024 up is as it was (P3, P6)', async ({ browser, request }) => {
    for (const size of [DESK, WIDE]) {
      const { page, close } = await open(browser, request, size)
      await go(page, RUNS, '[data-testid="testrun-table-wrap"]')
      const head = await headBoxes(page)
      if (size.w === 1440) await shot(page, 'runs-wide-1440-light', { head })
      const a = head.actions!
      expect.soft(Math.abs(a.b - head.count!.b), `${size.w}: P3: the actions hang from the count line`).toBeLessThanOrEqual(1)
      expect.soft(head.count!.y, `${size.w}: P3: the count under the title`).toBeGreaterThanOrEqual(head.title.b - 1)
      await expect.soft(page.getByTestId('testrun-sort-trigger'), `${size.w}: P6: no Sort in the row`).toHaveCount(0)
      await close()
    }
  })

  test('a count line that changes moves neither the title nor the actions (P4)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE)
    await go(page, RUNS, RUN_ROW)
    const before = await headBoxes(page)
    let release!: () => void
    const held = new Promise<void>((done) => (release = done))
    await page.route(RUNS_API, async (route) => {
      if (route.request().url().includes('after=')) {
        await held
        await route.fulfill({ json: { data: [], page: { total: 4000, limit: 1000 } } })
        return
      }
      const response = await route.fetch()
      const body = (await response.json()) as { page?: object; links?: object }
      body.page = { ...body.page, total: 4000 }
      body.links = { next: '/api/v1/projects/demo/testruns?after=more' }
      await route.fulfill({ response, json: body })
    })
    await page.reload()
    await expect(page.getByTestId('tor-page-header-count')).toContainText(/loading [\d,]+ of 4,000/)
    await settle(page)
    const during = await headBoxes(page)
    expect.soft([during.title.x, during.title.y], 'P4: the title keeps its place').toEqual([before.title.x, before.title.y])
    expect.soft([during.actions!.x, during.actions!.y], 'P4: the actions keep their place').toEqual([before.actions!.x, before.actions!.y])
    release()
    await close()
  })

  test('the styleguide oneRow header: actions too wide wrap under, a long title never pushes past (P2)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE)
    await go(page, '/_styleguide?s=TorPageHeader', '[data-testid="sg-section-tor-page-header"]')
    const wide = page.getByTestId('sg-onerow-wide')
    await expect(wide).toBeVisible()
    await wide.scrollIntoViewIfNeeded()
    const title = await box(wide.locator('h1'))
    const actions = await box(wide.locator('.tor-page-header-actions'))
    const header = await box(wide)
    expect.soft(actions.y, 'P2: the actions sit under the title').toBeGreaterThanOrEqual(title.b - 1)
    expect.soft(Math.abs(actions.r - header.r), 'P2: right-aligned').toBeLessThanOrEqual(1)
    // the buttons one by one: a box that may not wrap them lets them spill
    // out of its start, where no scroll width reads it
    const spilled = await wide.locator('.tor-page-header-actions button').evaluateAll(
      (els, edge) => els.filter((el) => el.getBoundingClientRect().left < edge.x - 0.5 || el.getBoundingClientRect().right > edge.r + 0.5).map((el) => el.textContent?.trim()),
      header,
    )
    expect.soft(spilled, 'P2: nothing past the page').toEqual([])
    const squeezed = await wide.locator('.tor-page-header-actions button').evaluateAll((els) =>
      els
        .filter((el) => {
          const words = document.createRange()
          words.selectNodeContents(el)
          return new Set([...words.getClientRects()].map((r) => Math.round(r.top))).size > 1
        })
        .map((el) => el.textContent?.trim()),
    )
    expect.soft(squeezed, 'P2: the actions wrap as buttons, none breaks its words').toEqual([])
    const long = page.getByTestId('sg-onerow-long')
    await long.scrollIntoViewIfNeeded()
    const longTitle = await box(long.locator('h1'))
    const longHead = await box(long)
    expect.soft(longTitle.r, 'P2: a long title stays inside the header').toBeLessThanOrEqual(longHead.r + 0.5)
    expect.soft((await box(long.locator('.tor-page-header-actions'))).r, 'P2: its actions too').toBeLessThanOrEqual(longHead.r + 0.5)
    expect.soft(await sideways(page), 'P2: nothing passes the page').toBeLessThanOrEqual(0)
    await close()
  })

  test('a row wider than the page: one line, scrolled, faded only where more lies (P7, P8)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, SMALL)
    await stageQuickFilters(page)
    await go(page, `${RUNS}?group_by=verdict%2Clifecycle%2Cexternal_ref`, '[data-testid="grouped-rows"]')
    const row = scroller(page)
    await expect(row).toBeVisible()
    const read = () =>
      row.evaluate((el) => ({
        over: el.scrollWidth - el.clientWidth,
        height: el.clientHeight,
        fade: el.getAttribute('data-scroll'),
        mask: getComputedStyle(el).maskImage,
      }))
    const start = await read()
    expect(start.over, 'P7: the row is wider than the page').toBeGreaterThan(1)
    expect.soft(start.height, 'P7: one line').toBeLessThanOrEqual(60)
    expect.soft(start.fade, 'P7: the fade is on the side that holds more').toBe('start')
    expect.soft(start.mask, 'P7: and it paints').toContain('to left')
    await row.evaluate((el) => (el.scrollLeft = el.scrollWidth))
    await expect.poll(async () => (await read()).fade, { message: 'P7: scrolled to the end' }).toBe('end')
    const last = await box(page.getByTestId('quick-chip-flt_b'))
    expect.soft(last.r, 'P7: the last part is reached by scrolling').toBeLessThanOrEqual(SMALL.w)
    expect.soft(await sideways(page), 'P7: the page does not scroll sideways').toBeLessThanOrEqual(0)
    await close()
  })

  test('a row that fits wears no fade (P7)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, TABLET)
    await go(page, RUNS, RUN_ROW)
    await expect(scroller(page)).toHaveAttribute('data-scroll', 'none')
    expect.soft(await scroller(page).evaluate((el) => getComputedStyle(el).maskImage), 'P7: no mask').toBe('none')
    await close()
  })

  test('at 800 with a mouse a wheel scrolls the row, then the page (P7)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, { w: 800, h: 380, touch: false })
    await stageQuickFilters(page)
    await go(page, `${RUNS}?group_by=verdict%2Clifecycle%2Cexternal_ref`, '[data-testid="grouped-rows"]')
    await expandGroups(page)
    const row = scroller(page)
    await expect(row, 'P7: the quick row').toBeVisible()
    const over = await row.evaluate((el) => el.scrollWidth - el.clientWidth)
    expect(over, 'P7: the row overflows at 800').toBeGreaterThan(1)
    const b = await box(row)
    await page.mouse.move(b.x + b.w / 2, b.y + b.h / 2)
    await page.mouse.wheel(0, 40)
    await expect.poll(() => row.evaluate((el) => el.scrollLeft), { message: 'P7: the wheel scrolls the row' }).toBeGreaterThan(0)
    const scrolled = () => page.evaluate(() => Math.max(window.scrollY, ...[...document.querySelectorAll('*')].map((e) => e.scrollTop)))
    expect.soft(await scrolled(), 'P7: the page has not moved yet').toBe(0)
    await page.mouse.wheel(0, 4000)
    await page.waitForTimeout(100)
    await page.mouse.wheel(0, 200)
    await expect.poll(scrolled, { message: 'P7: at its end the wheel passes to the page' }).toBeGreaterThan(0)
    await close()
  })

  test('Sort from the scrolled row opens whole, writes the order and takes focus back (P8)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, SMALL)
    await stageQuickFilters(page)
    await go(page, RUNS, RUN_ROW)
    const row = scroller(page)
    await expect(row, 'P8: the quick row').toBeVisible()
    await row.evaluate((el) => (el.scrollLeft = 30))
    const trigger = page.getByTestId('testrun-sort-trigger')
    await trigger.click()
    const menu = page.getByTestId('testrun-sort-menu')
    await expect(menu).toBeVisible()
    await page.waitForTimeout(300)
    const hidden = await menu.evaluate((el) =>
      [...el.querySelectorAll<HTMLElement>('button')]
        .filter((btn) => {
          const r = btn.getBoundingClientRect()
          const at = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
          return r.left < 0 || r.right > window.innerWidth || !at || !btn.contains(at)
        })
        .map((btn) => btn.textContent?.trim()),
    )
    expect.soft(hidden, 'P8: every entry of the menu is on the page').toEqual([])
    await menu.getByTestId('sort-start').click()
    await expect(page).toHaveURL(/order=start(%3A|:)desc/)
    await expect.soft(trigger, 'P8: focus returns to the trigger').toBeFocused()
    await close()
  })

  test('Sort stands while the first read is held back (P9)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE)
    let release!: () => void
    const held = new Promise<void>((done) => (release = done))
    await page.route(RUNS_API, async (route) => {
      await held
      await route.continue()
    })
    await page.goto(RUNS)
    await appReady(page)
    await expect(page.locator('.skel .tor-shimmer').first()).toBeVisible()
    await expect.soft(page.getByTestId('testrun-sort-trigger'), 'P9: Sort stands while loading').toBeVisible()
    release()
    await close()
  })

  test('the keyboard reaches Sort and its menu on a phone', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE)
    await go(page, RUNS, RUN_ROW)
    const trigger = page.getByTestId('testrun-sort-trigger')
    await trigger.focus()
    // forward and back, not back and forward: under the frozen clock the
    // filter a Shift+Tab visits never folds again, and the shot would show it
    await page.keyboard.press('Tab')
    await page.keyboard.press('Shift+Tab')
    await shot(page, 'runs-keyboard-sort-390-light')
    await expect(trigger).toBeFocused()
    await page.keyboard.press('Enter')
    await expect(page.getByTestId('testrun-sort-menu')).toBeVisible()
    await settle(page)
    await shot(page, 'runs-keyboard-menu-390-light')
    await close()
  })
})

// ── the row's controls under a finger ────────────────────────────────

test.describe('phone-lists: the shared row under a finger', () => {
  const ROWS: [string, string, string, string[]][] = [
    ['Test runs', RUNS, 'testrun-sort-trigger', ['testrun-sort-trigger', 'group-by-add', 'quick-chip-flt_a']],
    ['Test runs, grouped', `${RUNS}?group_by=verdict`, 'group-by-0', ['group-by-0', 'group-by-remove-0', 'group-by-add']],
    ['Test cases', CASES, 'cases-grouping-add', ['cases-grouping-add', 'quick-chip-flt_a', 'pill-failing', 'pill-muted']],
  ]
  for (const [name, path, ready, ids] of ROWS) {
    test(`${name}: every control of the row takes 44 by 44`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, PHONE)
      await stageQuickFilters(page)
      await go(page, path, `[data-testid="${ready}"]`)
      await expectAtStart(page, name)
      for (const id of ids) {
        const target = page.getByTestId(id)
        await expect(target).toBeVisible()
        const hit = await hitBox(target)
        expect.soft(hit.w, `${name}: ${id} is 44 wide under a finger`).toBeGreaterThanOrEqual(44)
        expect.soft(hit.h, `${name}: ${id} is 44 tall under a finger`).toBeGreaterThanOrEqual(44)
      }
      await close()
    })
  }
})

// ── Test cases and Defects ───────────────────────────────────────────

test.describe('phone-lists: Test cases', () => {
  const STATES = [
    ['flat', '', [[PHONE, 'light'], [PHONE, 'dark'], [SMALL, 'light'], [TABLET, 'light']]],
    ['package', '?view=tree', [[PHONE, 'light'], [PHONE, 'dark'], [SMALL, 'light']]],
    ['filtered', '?flaky=1', [[PHONE, 'light'], [PHONE, 'dark'], [SMALL, 'light']]],
  ] as const

  for (const [state, query, looks] of STATES) {
    for (const [size, theme] of looks as readonly (readonly [Size, Theme])[]) {
      test(`${state} at ${size.w} ${theme} (P5, P6, P10)`, async ({ browser, request }) => {
        const { page, failures, close } = await open(browser, request, size, theme)
        await go(page, `${CASES}${query}`, '[data-testid="pill-muted"]')
        await expect(page.getByTestId('cases-grouping')).toBeVisible()
        const cell = `cases ${state} ${size.w} ${theme}`
        const rows = await page.locator(CASE_ROW).count()
        const top = rows ? await firstTop(page, CASE_ROW) : null
        await shot(page, `cases-${state}-${size.w}-${theme}`, { top })
        if (state === 'flat' && size.w <= 390) expect.soft(top!, `${cell}: P5: the first test case`).toBeLessThanOrEqual(260)
        await expectRowOrder(page, ['cases-grouping', 'pill-failing', 'pill-flaky', 'pill-muted'], cell)
        if (state === 'filtered') await expectClearOfFade(page, 'pill-flaky', cell)
        else await expectAtStart(page, cell)
        if (size.w === 390) await axeZero(page, cell)
        expect(failures, `${cell}: zero failed fetches`).toEqual([])
        await close()
      })
    }
  }

  test('the first test case at 360 and the Tab order (P5, P6)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, SMALL)
    await go(page, CASES, CASE_ROW)
    expect.soft(await firstTop(page, CASE_ROW), 'P5: the first test case').toBeLessThanOrEqual(260)
    await expectTabOrder(page, page.getByTestId('cases-grouping-add'), ['cases-grouping', 'pill-failing', 'pill-flaky', 'pill-muted'], 'cases 360')
    await close()
  })

  test('a quick filter pressed, and one the keyboard reaches, stands clear of the fade (P7)', async ({ browser, request }) => {
    for (const size of [PHONE, SMALL]) {
      const { page, close } = await open(browser, request, size, 'light', false)
      await go(page, CASES, CASE_ROW)
      await page.getByTestId('pill-flaky').focus()
      await page.keyboard.press('Tab')
      await expect(page.getByTestId('pill-muted')).toBeFocused()
      await page.waitForTimeout(200)
      await expectClearOfFade(page, 'pill-muted', `cases ${size.w} Tab`)
      await page.getByTestId('pill-flaky').tap()
      await expect(page.getByTestId('cases-clear-filters')).toBeVisible()
      await page.waitForTimeout(200)
      await expectClearOfFade(page, 'pill-flaky', `cases ${size.w} pressed`)
      await close()
    }
  })

  test('an active saved quick filter stands clear of the fade, on arrival and pressed (P7)', async ({ browser, request }) => {
    const chip = (id: string, name: string, filter: string) => ({ id, projectId: 'demo', name, filter, favorite: true, scope: 'personal' })
    for (const size of [PHONE, SMALL]) {
      const { page, close } = await open(browser, request, size, 'light', false)
      await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) =>
        route.fulfill({ json: { data: [chip('flt_a', 'Nightly', 'muted==true'), chip('flt_b', 'Flaky on the release lane', 'flaky==true')] } }),
      )
      const saved = page.getByTestId('quick-chip-flt_b')
      await go(page, `${CASES}?filter=flaky%3D%3Dtrue&saved=flt_b`, '[data-testid="quick-chip-flt_b"]')
      await page.waitForTimeout(200)
      await expectClearOfFade(page, 'quick-chip-flt_b', `cases ${size.w} saved, arrival`)
      await go(page, CASES, '[data-testid="quick-chip-flt_b"]')
      await saved.tap()
      await expect(saved).toHaveAttribute('aria-pressed', 'true')
      await page.waitForTimeout(200)
      await expectClearOfFade(page, 'quick-chip-flt_b', `cases ${size.w} saved, pressed`)
      await close()
    }
  })

  test('a pressed saved chip stays on the row beside another filter (P7)', async ({ browser, request }) => {
    const chip = (id: string, name: string, filter: string) => ({ id, projectId: 'demo', name, filter, favorite: true, scope: 'personal' })
    const chips = [chip('flt_a', 'Linux x86', 'name=="linux"'), chip('flt_b', 'Windows 11', 'name=="windows"'), chip('flt_c', 'macOS arm64', 'name=="macos"')]
    for (const size of [PHONE, SMALL]) {
      const { page, close } = await open(browser, request, size, 'light', false)
      await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) => route.fulfill({ json: { data: chips } }))
      for (const [url, first, then] of [[CASES, 'quick-chip-flt_a', 'quick-chip-flt_c'], [`${CASES}?flaky=1`, '', 'quick-chip-flt_a']] as const) {
        await go(page, url, '[data-testid="quick-chip-flt_c"]')
        if (first) {
          await page.getByTestId(first).tap()
          await page.waitForTimeout(200)
        }
        await page.getByTestId(then).tap()
        await expect(page.getByTestId(then)).toHaveAttribute('aria-pressed', 'true')
        await page.waitForTimeout(200)
        await expectClearOfFade(page, then, `cases ${size.w} ${then} pressed beside ${first || 'Flaky'}`)
      }
      await close()
    }
  })

  test('a filter turned off from elsewhere is not followed (P7)', async ({ browser, request }) => {
    for (const size of [PHONE, SMALL]) {
      const { page, close } = await open(browser, request, size, 'light', false)
      await page.clock.install({ time: await worldNow(request) })
      await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) => route.fulfill({ json: { data: TWO } }))
      await go(page, CASES, '[data-testid="quick-chip-flt_a"]')
      await page.getByTestId('pill-muted').tap()
      await page.getByTestId('cases-clear-filters').tap()
      await expect(page.getByTestId('pill-muted')).toHaveAttribute('aria-pressed', 'false')
      await scroller(page).evaluate((el) => { el.scrollLeft = 0 })
      await page.getByTestId('case-status-passed').tap()
      await expect(page.getByTestId('cases-clear-filters')).toBeVisible()
      await page.waitForTimeout(300)
      await shotState(page, `unfollowed-cleared-${size.w}-light`, 'pill-muted')
      await expectAtStart(page, `cases ${size.w} Muted cleared, then a status`)

      await go(page, `${CASES}?flaky=1`, '[data-testid="quick-chip-flt_a"]')
      await page.getByTestId('quick-chip-flt_a').tap()
      await expect(page.getByTestId('quick-chip-flt_a')).toHaveAttribute('aria-pressed', 'true')
      // under a finger the named token draws no cross (openspec
      // fix-touch-floors-rest, R6): its card removes it
      await page.locator('.torfilter .tok.named').tap()
      await page.getByTestId('filter-named-remove').tap()
      await expect(page.getByTestId('quick-chip-flt_a')).toHaveAttribute('aria-pressed', 'false')
      await page.waitForTimeout(300)
      await shotState(page, `unfollowed-removed-${size.w}-light`, 'pill-flaky')
      await expectClearOfFade(page, 'pill-flaky', `cases ${size.w} Flaky, the chip beside it removed in the field`)
      await close()
    }
  })

  test('a filter pressed off is let go when the page changes by the bottom bar, Back or a key (P7)', async ({ browser, request }) => {
    for (const size of [PHONE, SMALL]) {
      const { page, close } = await open(browser, request, size, 'light', false)
      await page.clock.install({ time: await worldNow(request) })
      await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) => route.fulfill({ json: { data: TWO } }))
      const onThenOff = async (testid: string) => {
        for (const pressed of ['true', 'false']) {
          await page.getByTestId(testid).tap()
          await expect(page.getByTestId(testid)).toHaveAttribute('aria-pressed', pressed)
        }
      }
      const awayAndBack = async (query: RegExp) => {
        await page.getByTestId('bottom-bar').locator('a[href*="testcases"]').first().tap()
        await expect(page).not.toHaveURL(query)
        await page.goBack()
        await expect(page).toHaveURL(query)
        await page.waitForTimeout(300)
      }

      await go(page, `${CASES}?status=failed`, '[data-testid="quick-chip-flt_a"]')
      await onThenOff('pill-muted')
      await scroller(page).evaluate((el) => { el.scrollLeft = 0 })
      await awayAndBack(/status=failed/)
      await shotState(page, `bottombar-back-muted-${size.w}-light`, 'pill-muted')
      await expectAtStart(page, `cases ${size.w} Muted pressed off, Back to a status`)

      await go(page, `${CASES}?flaky=1`, '[data-testid="quick-chip-flt_a"]')
      await onThenOff('quick-chip-flt_a')
      await awayAndBack(/flaky=1/)
      await shotState(page, `bottombar-back-flaky-${size.w}-light`, 'pill-flaky')
      await expectClearOfFade(page, 'pill-flaky', `cases ${size.w} the chip beside Flaky pressed off, Back to Flaky`)

      await go(page, CASES, '[data-testid="quick-chip-flt_a"]')
      await onThenOff('pill-muted')
      await scroller(page).evaluate((el) => { el.scrollLeft = 0 })
      await page.keyboard.press('/')
      await expect(page.locator('.torfilter input').first()).toBeFocused()
      await page.keyboard.type('name=="retried"')
      await page.keyboard.press('Enter')
      await expect(page).toHaveURL(/retried/)
      await page.waitForTimeout(300)
      await expectAtStart(page, `cases ${size.w} Muted pressed off, then a search by keys alone`)
      await close()
    }
  })

  test('a pill pressed off stays under the finger when the same tap commits a value edited in the field (P7)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, TABLET, 'light', false)
    await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) => route.fulfill({ json: { data: SEVEN } }))
    await go(page, `${savedOn('name=="n1";milestone=="x"', 'flt_1')}&muted=1`, '[data-testid="quick-chip-flt_1"]')
    await page.locator('.torfilter').first().tap()
    await page.locator('.torfilter .tok-editbtn').last().tap()
    await page.getByTestId('filter-value-edit').fill('other')
    await page.getByTestId('pill-muted').tap()
    await expect(page.getByTestId('pill-muted')).toHaveAttribute('aria-pressed', 'false')
    await expect(page).toHaveURL(/other/)
    await page.waitForTimeout(500)
    await shotState(page, 'field-commit-muted-820-light', 'pill-muted')
    await expectClearOfFade(page, 'pill-muted', 'cases 820 Muted pressed off, a value committed by the same tap')
    await close()
  })

  // the pair of the state above (A18), and Clear's own hit area in it
  for (const [size, theme] of [[PHONE, 'light'], [PHONE, 'dark'], [SMALL, 'light']] as const) {
    test(`a saved quick filter active at ${size.w} ${theme}: its chip whole, Clear takes a finger (P7)`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, size, theme)
      const chip = (id: string, name: string, filter: string) => ({ id, projectId: 'demo', name, filter, favorite: true, scope: 'personal' })
      await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) =>
        route.fulfill({ json: { data: [chip('flt_a', 'Nightly', 'muted==true'), chip('flt_b', 'Flaky on the release lane', 'flaky==true')] } }),
      )
      const cell = `cases ${size.w} ${theme} saved`
      await go(page, `${CASES}?filter=flaky%3D%3Dtrue&saved=flt_b`, '[data-testid="quick-chip-flt_b"]')
      await page.waitForTimeout(200)
      const measured = { row: await box(scroller(page)), chip: await box(page.getByTestId('quick-chip-flt_b')), clear: await box(page.getByTestId('cases-clear-filters')) }
      await shot(page, `cases-saved-${size.w}-${theme}`, measured)
      await expectClearOfFade(page, 'quick-chip-flt_b', cell)
      await axeZero(page, cell)
      // after the shot: the measure scrolls its target into view
      const hit = await hitBox(page.getByTestId('cases-clear-filters'))
      console.log(`clear ${SIDE}@${COMMIT} ${cell}: ${hit.w} by ${hit.h}`)
      expect.soft(hit.h, `${cell}: Clear is 44 tall under a finger`).toBeGreaterThanOrEqual(44)
      await close()
    })
  }

  test('Clear stays in view while the row scrolls, and the Group by picker opens whole (P10)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, SMALL)
    await go(page, `${CASES}?flaky=1&muted=1&view=tree`, '[data-testid="cases-clear-filters"]')
    await page.getByTestId('cases-grouping-0').click()
    const picker = page.locator('.tor-pop')
    await expect(picker).toBeVisible()
    await page.waitForTimeout(400)
    await shot(page, 'cases-picker-360-light')
    const p = await box(picker)
    expect.soft(p.x, 'P10: the picker starts on the page').toBeGreaterThanOrEqual(0)
    expect.soft(p.r, 'P10: the picker ends on the page').toBeLessThanOrEqual(SMALL.w)
    const point = await picker.evaluate((el) => {
      const r = el.getBoundingClientRect()
      return el.contains(document.elementFromPoint(r.left + r.width / 2, r.bottom - 8))
    })
    expect.soft(point, 'P10: nothing clips the picker').toBe(true)
    await page.keyboard.press('Escape')
    await expect(picker).toHaveCount(0)

    const row = scroller(page)
    const clear = page.getByTestId('cases-clear-filters')
    await expect(row, 'P10: the quick row').toBeVisible()
    expect(await row.evaluate((el) => el.scrollWidth - el.clientWidth), 'P10: the row overflows').toBeGreaterThan(1)
    const before = await box(clear)
    await row.evaluate((el) => (el.scrollLeft = el.scrollWidth))
    await page.waitForTimeout(200)
    const after = await box(clear)
    expect.soft([after.x, after.y], 'P10: Clear does not scroll with the row').toEqual([before.x, before.y])
    expect.soft(after.r, 'P10: Clear is on the page').toBeLessThanOrEqual(SMALL.w)
    expect.soft(after.x, 'P10: Clear is on the page').toBeGreaterThanOrEqual(0)
    await close()
  })

  // R2's one line and its wheel hold up to 1023 with a mouse too, not on a
  // touch screen alone
  test('at 700 with a mouse the row is one line, faded, and takes the wheel (P7)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, { w: 700, h: 500, touch: false })
    await stageQuickFilters(page)
    await go(page, CASES, '[data-testid="quick-chip-flt_b"]')
    const row = scroller(page)
    expect(await row.evaluate((el) => el.scrollWidth - el.clientWidth), 'P7: the row overflows at 700').toBeGreaterThan(1)
    expect.soft(await row.evaluate((el) => el.clientHeight), 'P7: one line').toBeLessThanOrEqual(60)
    await expect.soft(row, 'P7: the fade is on the side that holds more').toHaveAttribute('data-scroll', 'start')
    expect.soft(await row.evaluate((el) => getComputedStyle(el).maskImage), 'P7: and it paints').toContain('to left')
    const b = await box(row)
    await page.mouse.move(b.x + b.w / 2, b.y + b.h / 2)
    await page.mouse.wheel(0, 40)
    await expect.poll(() => row.evaluate((el) => el.scrollLeft), { message: 'P7: the wheel scrolls the row' }).toBeGreaterThan(0)
    await close()
  })

  test('from 1024 up the rows are as they were', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, WIDE)
    await go(page, CASES, CASE_ROW)
    await shot(page, 'cases-wide-1440-light')
    await close()
  })
})

test.describe('phone-lists: Defects', () => {
  test('the list at 390 does not move (P5, P6)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE)
    await go(page, DEFECTS, DEFECT_ROW)
    const top = await firstTop(page, DEFECT_ROW)
    await shot(page, 'defects-list-390-light', { top })
    expect.soft(top, 'P5: the first defect').toBeLessThanOrEqual(270)
    await expectRowOrder(page, ['registry-sort', 'registry-group', 'registry-category', 'registry-override'], 'defects 390')
    await expectTabOrder(page, page.getByTestId('registry-sort'), ['registry-sort', 'registry-group', 'registry-category', 'registry-override'], 'defects 390')
    await close()
  })
})

// ── the reveal's matrix ──────────────────────────────────────────────

const mine = (id: string, name: string, filter: string) => ({ id, projectId: 'demo', name, filter, favorite: true, scope: 'personal' })
const PLATFORMS = [mine('flt_a', 'Linux x86', 'name=="linux"'), mine('flt_b', 'Windows 11', 'name=="windows"'), mine('flt_c', 'macOS arm64', 'name=="macos"')]
const LANE_CHIP = mine('flt_b', 'Flaky on the release lane', 'flaky==true')
/** too wide together for a phone's row */
const TWO = [mine('flt_a', 'Nightly', 'muted==true'), LANE_CHIP]
/** wider than the row on its own */
const WIDE_NAME = [mine('flt_a', 'Nightly', 'muted==true'), mine('flt_b', 'Everything flaky on the release lane since the last cut', 'flaky==true')]
/** the row holds six chips: the seventh is in More alone */
const SEVEN = [1, 2, 3, 4, 5, 6, 7].map((i) => mine(`flt_${i}`, `Saved ${i}`, `name=="n${i}"`))

/** the filter field's named token holds its remove control inside its own
 *  button (TorFilter, which this change does not touch) */
const NAMED_TOKEN_NEST = 'serious nested-interactive: .named'

const savedOn = (filter: string, id: string) => `${CASES}?filter=${encodeURIComponent(filter)}&saved=${id}`

/** `go` arrives and reads what stands whole; `tap` presses a control, which
 *  then stands whole (`shot`: the state the pair shows); `reach` scrolls by
 *  hand to a control, where the row then lets it stand */
type Step =
  | { go: string; whole: string[]; startOf?: string; absent?: string; named?: string; shot?: true }
  | { tap: string; start?: true; shot?: true }
  | { reach: string }

const MATRIX: { state: string; chips: object[]; steps: Step[] }[] = [
  {
    state: 'one-pill',
    chips: [],
    steps: [{ go: `${CASES}?muted=1`, whole: ['pill-muted'] }, { go: CASES, whole: [] }, { tap: 'pill-muted', shot: true }],
  },
  {
    state: 'two-pills',
    chips: [],
    steps: [
      { go: `${CASES}?failing=1&muted=1`, whole: ['pill-failing', 'pill-muted'] },
      { go: `${CASES}?failing=1`, whole: ['pill-failing'] },
      { tap: 'pill-muted', shot: true },
      { tap: 'pill-failing' },
    ],
  },
  {
    state: 'one-chip',
    chips: [LANE_CHIP],
    steps: [{ go: savedOn('flaky==true', 'flt_b'), whole: ['quick-chip-flt_b'] }, { go: CASES, whole: [] }, { tap: 'quick-chip-flt_b', shot: true }],
  },
  {
    state: 'two-chips',
    chips: TWO,
    steps: [
      { go: savedOn('muted==true', 'flt_a'), whole: ['quick-chip-flt_a'] },
      { tap: 'quick-chip-flt_b', shot: true },
      { reach: 'quick-chip-flt_a' },
    ],
  },
  {
    state: 'pill-then-chip',
    chips: TWO,
    steps: [{ go: `${CASES}?flaky=1`, whole: ['pill-flaky'] }, { tap: 'quick-chip-flt_a', shot: true }],
  },
  {
    state: 'chip-then-pill',
    chips: TWO,
    steps: [{ go: savedOn('flaky==true', 'flt_b'), whole: ['quick-chip-flt_b'] }, { tap: 'pill-muted', shot: true }],
  },
  {
    state: 'three-chips',
    chips: PLATFORMS,
    steps: [
      { go: savedOn('name=="linux"', 'flt_a'), whole: ['quick-chip-flt_a'] },
      { tap: 'quick-chip-flt_b' },
      { tap: 'quick-chip-flt_c', shot: true },
      { tap: 'quick-chip-flt_a' },
    ],
  },
  {
    state: 'past-sixth',
    chips: SEVEN,
    steps: [
      { go: savedOn('name=="n7"', 'flt_7'), whole: [], absent: 'quick-chip-flt_7', named: 'Saved 7', shot: true },
      { tap: 'quick-chip-flt_6', shot: true },
    ],
  },
  {
    state: 'wide-name',
    chips: WIDE_NAME,
    steps: [
      { go: savedOn('flaky==true', 'flt_b'), whole: [], startOf: 'quick-chip-flt_b' },
      { go: CASES, whole: [] },
      { tap: 'quick-chip-flt_b', start: true, shot: true },
    ],
  },
]

/** a part too wide for the row starts where the left fade ends */
async function expectItsStart(page: Page, testid: string, cell: string): Promise<void> {
  const at = await fadeRoom(page, testid)
  expect.soft(Math.abs(at.left), `${cell}: ${testid} starts at the left fade (${at.left})`).toBeLessThanOrEqual(1)
}

/** the state as it stands: its pair (A18), with where the named control is */
async function shotState(page: Page, name: string, testid: string | undefined): Promise<void> {
  const room = testid ? await fadeRoom(page, testid) : null
  const scrolled = await scroller(page).evaluate((el) => el.scrollLeft)
  await shot(page, name, { control: testid ?? null, room, scrolled, field: await page.locator('.torfilter').first().innerText() })
}

test.describe('phone-lists: the reveal, every state the row can hold (P7)', () => {
  for (const { state, chips, steps } of MATRIX) {
    const looks: [Size, Theme][] = [[PHONE, 'light'], [SMALL, 'light']]
    if (state === 'two-chips') looks.push([PHONE, 'dark'])
    for (const [size, theme] of looks) {
      test(`${state} at ${size.w} ${theme}`, async ({ browser, request }) => {
        const { page, failures, close } = await open(browser, request, size, theme, false)
        // the world's own time, running: a press is read, and both sides of
        // the pair say the same "ago"
        await page.clock.install({ time: await worldNow(request) })
        await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) => route.fulfill({ json: { data: chips } }))
        const name = `matrix-${state}-${size.w}-${theme}`
        for (const [i, step] of steps.entries()) {
          const cell = `${state} ${size.w} ${theme} step ${i + 1}`
          if ('go' in step) {
            await go(page, step.go, chips.length ? '[data-testid^="quick-chip-flt_"]' : '[data-testid="pill-muted"]')
            await page.waitForTimeout(300)
            if (step.shot) await shotState(page, `${name}-arrival`, step.startOf ?? step.whole[0])
            for (const id of step.whole) await expectClearOfFade(page, id, `${cell}, arrival`)
            if (step.startOf) await expectItsStart(page, step.startOf, `${cell}, arrival`)
            if (step.absent) {
              await expect(page.getByTestId(step.absent)).toHaveCount(0)
              await expectAtStart(page, `${cell}, arrival`)
            }
            if (step.named) await expect.soft(page.locator('.torfilter').first(), `${cell}: the field names it`).toContainText(step.named)
          } else if ('tap' in step) {
            const control = page.getByTestId(step.tap)
            const was = await control.getAttribute('aria-pressed')
            await control.tap()
            await expect(control).toHaveAttribute('aria-pressed', was === 'true' ? 'false' : 'true')
            await page.waitForTimeout(500)
            if (step.shot) await shotState(page, name, step.tap)
            if (step.start) await expectItsStart(page, step.tap, `${cell}, pressed`)
            else await expectClearOfFade(page, step.tap, `${cell}, pressed`)
          } else {
            await scroller(page).evaluate((el, id) => {
              const part = el.querySelector(`[data-testid="${id}"]`)!
              el.scrollLeft += part.getBoundingClientRect().left - el.getBoundingClientRect().left - 24
            }, step.reach)
            await page.waitForTimeout(300)
            await expectClearOfFade(page, step.reach, `${cell}, reached by a scroll`)
          }
        }
        await axeZero(page, `${state} ${size.w} ${theme}`, [NAMED_TOKEN_NEST])
        expect(failures, `${state} ${size.w} ${theme}: zero failed fetches`).toEqual([])
        await close()
      })
    }
  }
})

// ── a filter that is off is followed only after its own press ────────

/** `toStart` scrolls the row back by hand; the rest changes the filters */
type Act = { tap: string } | { clear: true } | { toStart: true } | { status: string } | { type: string }

/** `on`: the filter still on at the end; none, and no quick filter is */
const SEQUENCES: { state: string; chips: object[]; path: string; acts: Act[]; on?: string }[] = [
  { state: 'clear-then-status', chips: [], path: CASES, acts: [{ tap: 'pill-muted' }, { clear: true }, { toStart: true }, { status: 'Failed' }] },
  { state: 'off-then-status', chips: [], path: CASES, acts: [{ tap: 'pill-muted' }, { tap: 'pill-muted' }, { toStart: true }, { status: 'Failed' }] },
  { state: 'clear-then-search', chips: [], path: CASES, acts: [{ tap: 'pill-muted' }, { clear: true }, { toStart: true }, { type: 'api' }] },
  { state: 'chip-off-then-status', chips: TWO, path: CASES, acts: [{ tap: 'quick-chip-flt_b' }, { tap: 'quick-chip-flt_b' }, { toStart: true }, { status: 'Failed' }] },
  {
    state: 'chip-off-beside-one-then-search',
    chips: TWO,
    path: savedOn('muted==true', 'flt_a'),
    acts: [{ tap: 'quick-chip-flt_b' }, { tap: 'quick-chip-flt_b' }, { toStart: true }, { type: 'api' }],
    on: 'quick-chip-flt_a',
  },
]

async function act(page: Page, a: Act): Promise<void> {
  if ('tap' in a) {
    const control = page.getByTestId(a.tap)
    const was = await control.getAttribute('aria-pressed')
    await control.tap()
    await expect(control).toHaveAttribute('aria-pressed', was === 'true' ? 'false' : 'true')
  } else if ('clear' in a) {
    await page.getByTestId('cases-clear-filters').tap()
    await expect(page.getByTestId('cases-clear-filters')).toHaveCount(0)
  } else if ('toStart' in a) {
    await scroller(page).evaluate((el) => (el.scrollLeft = 0))
  } else if ('status' in a) {
    await page.locator('.rp-statusrow button').filter({ hasText: a.status }).tap()
    await expect(page.getByTestId('cases-clear-filters')).toBeVisible()
  } else {
    const input = page.locator('.torfilter input').first()
    await input.tap()
    await input.fill(a.type)
    await input.press('Enter')
    await expect(page).toHaveURL(new RegExp(a.type))
  }
  await page.waitForTimeout(700)
}

/** the states an arrival by link can hold with several filters on. `whole`:
 *  the ones the row shows; where that is not every one, they are too wide
 *  together for any scroll to show them all (the pills first, else the first
 *  chip) */
const ARRIVALS: { state: string; chips: object[]; path: string; on: string[]; whole: string[] }[] = [
  {
    state: 'arrival-two-chips',
    chips: PLATFORMS,
    path: savedOn('name=="linux",name=="macos"', 'flt_a,flt_c'),
    on: ['quick-chip-flt_a', 'quick-chip-flt_c'],
    whole: ['quick-chip-flt_a'],
  },
  {
    state: 'arrival-pill-chip',
    chips: TWO,
    path: `${savedOn('muted==true', 'flt_a')}&flaky=1`,
    on: ['quick-chip-flt_a', 'pill-flaky'],
    whole: ['pill-flaky'],
  },
  {
    state: 'arrival-three-pills',
    chips: [],
    path: `${CASES}?failing=1&flaky=1&muted=1`,
    on: ['pill-failing', 'pill-flaky', 'pill-muted'],
    whole: ['pill-failing', 'pill-flaky', 'pill-muted'],
  },
]

/** what the named parts take of the row, end to end, and the room between
 *  the fades */
async function spanAndRoom(page: Page, testids: string[]): Promise<{ span: number; room: number }> {
  return scroller(page).evaluate((el, ids) => {
    const boxes = ids.map((id) => el.querySelector(`[data-testid="${id}"]`)!.getBoundingClientRect())
    const span = Math.max(...boxes.map((b) => b.right)) - Math.min(...boxes.map((b) => b.left))
    return { span, room: el.getBoundingClientRect().width - 48 }
  }, testids)
}

async function openStaged(browser: Browser, request: APIRequestContext, size: Size, chips: object[], path: string): Promise<Opened> {
  const opened = await open(browser, request, size, 'light', false)
  const { page } = opened
  await page.clock.install({ time: await worldNow(request) })
  await page.route(/\/api\/v1\/projects\/demo\/filters(\?.*)?$/, (route) => route.fulfill({ json: { data: chips } }))
  await go(page, path, chips.length ? '[data-testid^="quick-chip-flt_"]' : '[data-testid="pill-muted"]')
  await page.waitForTimeout(300)
  return opened
}

test.describe('phone-lists: a filter turned off is let go, and arrival (P7)', () => {
  for (const size of [PHONE, SMALL]) {
    for (const { state, chips, path, acts, on } of SEQUENCES) {
      test(`${state} at ${size.w}`, async ({ browser, request }) => {
        const { page, failures, close } = await openStaged(browser, request, size, chips, path)
        const cell = `${state} ${size.w}`
        for (const a of acts) await act(page, a)
        await shotState(page, `sequence-${state}-${size.w}-light`, on)
        await expect(scroller(page).locator('.rp-qbtn.on, .tqc-chip.pressed'), `${cell}: the filters on`).toHaveCount(on ? 1 : 0)
        if (on) await expectClearOfFade(page, on, cell)
        await expectAtStart(page, cell)
        await axeZero(page, cell, [NAMED_TOKEN_NEST])
        // the bare word is a filter the server refuses, and says so with a 400
        expect(failures.filter((f) => !/^400 GET .*[?&]filter=(muted%3D%3Dtrue%3B)?api$/.test(f)), `${cell}: zero failed fetches`).toEqual([])
        await close()
      })
    }

    for (const { state, chips, path, on, whole } of ARRIVALS) {
      test(`${state} at ${size.w}`, async ({ browser, request }) => {
        const { page, failures, close } = await openStaged(browser, request, size, chips, path)
        const cell = `${state} ${size.w}`
        await shotState(page, `${state}-${size.w}-light`, on[on.length - 1])
        for (const id of on) await expect(page.getByTestId(id), `${cell}: on`).toHaveAttribute('aria-pressed', 'true')
        const rooms = Object.fromEntries(await Promise.all(on.map(async (id) => [id, await fadeRoom(page, id)])))
        const fit = await spanAndRoom(page, on)
        console.log(`room ${SIDE}@${COMMIT} ${cell}: ${JSON.stringify({ ...fit, rooms })}`)
        for (const id of whole) await expectClearOfFade(page, id, cell)
        if (whole.length < on.length) expect.soft(fit.span, `${cell}: no scroll shows them all`).toBeGreaterThan(fit.room)
        await axeZero(page, cell, [NAMED_TOKEN_NEST])
        expect(failures, `${cell}: zero failed fetches`).toEqual([])
        await close()
      })
    }
  }
})

// ── the other heads ──────────────────────────────────────────────────

test.describe('phone-lists: the other page heads keep theirs', () => {
  for (const [name, path] of [['milestones', MILESTONES], ['projects', '/projects'], ['storage', '/storage']] as const) {
    test(`${name} at 390 (P3)`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, PHONE)
      await go(page, path, 'header.tor-page-header h1')
      await expect(page.locator('header.tor-page-header h1')).toBeVisible()
      await page.waitForLoadState('networkidle')
      await settle(page)
      const head = await headBoxes(page)
      await shot(page, `head-${name}-390-light`, { head })
      if (head.actions) expect.soft(head.actions.y, `${name}: P3: the actions stay under the title`).toBeGreaterThanOrEqual(head.title.b - 1)
      await close()
    })
  }

  test('milestones at 1440', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, WIDE)
    await go(page, MILESTONES, 'header.tor-page-header h1')
    await expect(page.getByTestId('tor-page-header-count')).toBeVisible()
    await shot(page, 'milestones-wide-1440-light', { head: await headBoxes(page) })
    await close()
  })
})

// ── Unassigned runs ──────────────────────────────────────────────────

test.describe('phone-lists: Unassigned runs', () => {
  const LOOKS: [Size, Theme][] = [[PHONE, 'light'], [PHONE, 'dark'], [TABLET, 'light'], [DESK, 'light']]

  for (const [size, theme] of LOOKS) {
    test(`the list at ${size.w} ${theme} (P13)`, async ({ browser, request }) => {
      const { page, failures, close } = await open(browser, request, size, theme)
      await go(page, UNASSIGNED, LANE_ROW)
      const cell = `unassigned ${size.w} ${theme}`
      await shot(page, `unassigned-list-${size.w}-${theme}`)
      if (size.w >= 1024) {
        await expect.soft(page.locator('[data-testid="unassigned-lane"] table'), `${cell}: P13: the table`).toBeVisible()
      } else {
        await expect.soft(page.locator('[data-testid="unassigned-lane"] table'), `${cell}: P13: run rows, no table`).toHaveCount(0)
        expect.soft(await sideways(page), `${cell}: P13: nothing scrolls sideways`).toBeLessThanOrEqual(0)
        const outside = await page.locator(LANE_TRIGGER).evaluateAll((els) =>
          els.filter((el) => {
            const r = el.getBoundingClientRect()
            return r.left < 0 || r.right > window.innerWidth
          }).length,
        )
        expect.soft(outside, `${cell}: P13: every row's control is inside the page`).toBe(0)
        expect.soft(await page.locator(LANE_TRIGGER).count(), `${cell}: P13: every row has one`).toBe(await page.locator(LANE_ROW).count())
      }
      if (size.w === 390) await axeZero(page, cell)
      expect(failures, `${cell}: zero failed fetches`).toEqual([])
      await close()
    })

    test(`the picker open at ${size.w} ${theme}`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, size, theme)
      await go(page, UNASSIGNED, LANE_ROW)
      await page.locator(LANE_TRIGGER).first().click()
      await expect(page.getByTestId('milestone-pop')).toBeVisible()
      await settle(page)
      await shot(page, `unassigned-picker-${size.w}-${theme}`)
      await close()
    })
  }

  test('nothing scrolls sideways at 360, and the control takes a finger (P13, P14)', async ({ browser, request }) => {
    for (const size of [PHONE, SMALL]) {
      const { page, close } = await open(browser, request, size)
      await go(page, UNASSIGNED, LANE_ROW)
      expect.soft(await sideways(page), `${size.w}: P13: nothing scrolls sideways`).toBeLessThanOrEqual(0)
      const rows = page.locator('[data-testid="unassigned-lane"] li.tor-list-row')
      expect(await rows.count(), `${size.w}: the run rows`).toBeGreaterThan(2)
      await expectThreeLines(page, 'ul[data-testid="unassigned-rows"]', `unassigned ${size.w}`, 4)
      // the second row: it has a neighbour above and below for the band to cross
      const row = rows.nth(1)
      const hit = await hitBox(row.getByTestId('milestone-trigger'))
      const rb = await box(row)
      expect.soft(hit.w, `${size.w}: P14: the control's hit box is 44 wide`).toBeGreaterThanOrEqual(44)
      expect.soft(hit.h, `${size.w}: P14: and 44 tall`).toBeGreaterThanOrEqual(44)
      expect.soft(hit.y0, `${size.w}: P14: it starts inside its own row`).toBeGreaterThanOrEqual(rb.y)
      expect.soft(hit.y1, `${size.w}: P14: and ends inside it`).toBeLessThanOrEqual(rb.b)
      // the walk stops at a neighbour that paints over the band, so the
      // band's own box is read too: it must not reach past the hairline
      const band = await row.getByTestId('milestone-trigger').evaluate((el) => {
        const r = el.getBoundingClientRect()
        const h = Math.max(r.height, parseFloat(getComputedStyle(el, '::before').height) || 0)
        const mid = r.top + r.height / 2
        return { top: mid - h / 2, bottom: mid + h / 2 }
      })
      expect.soft(band.top, `${size.w}: P14: the band starts inside its row`).toBeGreaterThanOrEqual(rb.y - 0.5)
      expect.soft(band.bottom, `${size.w}: P14: the band ends inside its row`).toBeLessThanOrEqual(rb.b + 0.5)
      await close()
    }
  })

  test('a tap and a key on the control open the picker, on the row the run (P14)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE)
    await go(page, UNASSIGNED, LANE_ROW)
    const address = page.url()
    // the table row is the base's, so it leaves the same two shots
    const row = page.locator('[data-testid="unassigned-lane"] :is(li.tor-list-row, tbody tr)').nth(1)
    const trigger = row.getByTestId('milestone-trigger')
    const pop = page.getByTestId('milestone-pop')
    await expect(trigger).toBeVisible()
    // a row opens its run through a lazily loaded route: a wrong open needs a
    // moment to show before the address is read
    const stays = async (what: string) => {
      await page.waitForTimeout(700)
      expect(page.url(), `P14: ${what}: the address stays`).toBe(address)
      await expect(pop, `P14: ${what}: and the picker stands`).toBeVisible()
    }
    await trigger.tap()
    await expect(pop, 'P14: a tap on the control opens the picker').toBeVisible()
    await stays('a tap on the control')
    await page.keyboard.press('Escape')
    await expect(pop).toHaveCount(0)

    await trigger.focus()
    await shot(page, 'unassigned-keyboard-focus-390-light')
    await page.keyboard.press('Enter')
    await expect(pop, 'P14: Enter on the control opens the picker').toBeVisible()
    await settle(page)
    await shot(page, 'unassigned-keyboard-picker-390-light')
    await stays('Enter on the control')
    // Enter and Space in the picker's field reach no row
    await page.keyboard.press('Space')
    await page.keyboard.press('Escape')
    await expect(pop).toHaveCount(0)
    await trigger.focus()
    await page.keyboard.press('Space')
    await expect(pop, 'P14: Space on the control opens the picker').toBeVisible()
    await stays('Space on the control')
    await page.keyboard.press('Escape')
    await expect(pop).toHaveCount(0)

    const id = (await row.getAttribute('data-testrun'))!
    const report = new RegExp(`/testruns/${id}/report`)
    for (const key of ['Enter', 'Space']) {
      await row.focus()
      await page.keyboard.press(key)
      await expect(page, `P14: ${key} on the focused row opens the run`).toHaveURL(report)
      await go(page, UNASSIGNED, LANE_ROW)
    }
    await page.locator(`[data-testid="unassigned-${id}"] .tor-list-row-status`).tap()
    await expect(page, 'P14: a tap on the row opens the run').toHaveURL(report)
    await close()
  })

  // under the running clock: with the clock frozen a press that does reach
  // the row changes no address, so the cell above could not see it
  test('a tap on the control never opens the run, the clock running (P14)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE, 'light', false)
    await go(page, UNASSIGNED, LANE_ROW)
    const trigger = page.locator('[data-testid="unassigned-lane"] li.tor-list-row').nth(1).getByTestId('milestone-trigger')
    await trigger.tap()
    await expect(page.getByTestId('milestone-pop')).toBeVisible()
    // the run's route is loaded lazily: give a wrong open time to show
    await page.waitForTimeout(1200)
    expect(page.url(), 'P14: the address stays').not.toContain('/testruns/')
    await expect(page.getByTestId('milestone-pop'), 'P14: and the picker stands').toBeVisible()
    await close()
  })

  // the popover closes on the press and the click goes on: the row under the
  // finger must not take it. The clock runs, as in the cell above
  test('a tap outside an open picker closes it and does nothing else (P14)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE, 'light', false)
    await go(page, UNASSIGNED, LANE_ROW)
    const address = page.url()
    const rows = page.locator('[data-testid="unassigned-lane"] li.tor-list-row')
    const trigger = rows.nth(2).getByTestId('milestone-trigger')
    const pop = page.getByTestId('milestone-pop')
    // the row's status and its reference's link, both above the open picker
    for (const [what, part] of [['the row', '.tor-list-row-status'], ["the row's reference", '.ref']] as const) {
      await trigger.tap()
      await expect(pop, `P14: ${what}: the picker opens`).toBeVisible()
      await settle(page)
      if (what === 'the row') await shot(page, 'unassigned-tap-outside-open-390-light')
      await rows.nth(0).locator(part).tap()
      // the run's route is loaded lazily: give a wrong open time to show
      await page.waitForTimeout(1200)
      if (what === 'the row') await shot(page, 'unassigned-tap-outside-after-390-light')
      expect(page.url(), `P14: a tap on ${what} beside an open picker: the address stays`).toBe(address)
      await expect(pop, `P14: ${what}: the picker is closed`).toHaveCount(0)
      await expect(rows.nth(0), `P14: ${what}: the list still stands`).toBeVisible()
    }
    // with no picker open the same tap opens the run again
    const id = (await rows.nth(0).getAttribute('data-testrun'))!
    await rows.nth(0).locator('.tor-list-row-status').tap()
    await expect(page, 'P14: the next tap on the row opens the run').toHaveURL(new RegExp(`/testruns/${id}/report`))
    await close()
  })

  test('assigning takes the row away and lowers the count; the control is not in the row name (P15)', async ({ browser, request }) => {
    const { page, close } = await open(browser, request, PHONE)
    await go(page, UNASSIGNED, LANE_ROW)
    const rows = page.locator('[data-testid="unassigned-lane"] li.tor-list-row')
    const row = rows.nth(1)
    await expect(row).toBeVisible()
    const id = (await row.getAttribute('data-testrun'))!
    const name = await row.ariaSnapshot()
    const label = name.split('\n')[0]!
    expect.soft(label, `P15: the row's name carries its run's totals (${label})`).toContain('Run totals')
    expect.soft(label, `P15: and not the control's word (${label})`).not.toContain('Unassigned')
    const count = page.getByTestId('milestones-tab-unassigned').locator('.tab-count')
    const before = Number(await count.innerText())
    const listed = await rows.count()
    // the node a third row draws with: kept rows are never redrawn for
    // another run
    await rows.nth(2).evaluate((el) => el.setAttribute('data-pl-node', el.getAttribute('data-testrun')!))
    try {
      await row.getByTestId('milestone-trigger').tap()
      await page.getByTestId('milestone-pop').getByRole('option').filter({ hasNotText: /Clear|Create/ }).first().click()
      await expect(page.locator(`[data-testid="unassigned-${id}"]`), 'P15: the row leaves').toHaveCount(0)
      await expect(rows).toHaveCount(listed - 1)
      await expect(count, 'P15: the count is one lower').toHaveText(String(before - 1))
      const moved = await page.locator('[data-pl-node]').evaluate((el) => el.getAttribute('data-pl-node') !== el.getAttribute('data-testrun'))
      expect.soft(moved, 'P15: a row is keyed by its run, never by its place').toBe(false)
    } finally {
      const reset = await request.post(`/api/v1/projects/demo/testruns/${id}/milestone`, { data: { milestoneId: '' } })
      expect(reset.ok(), 'the run is unassigned again').toBe(true)
    }
    await close()
  })
})

// ── the evidence at the other widths ─────────────────────────────────

// The cells above shoot the widths they measure. The pair is read at 390,
// 820 and 1024 in both themes, so these shoot the rest and assert nothing
// but that the state was reached.
test.describe('phone-lists: the evidence at the other widths', () => {
  test.skip(!SHOTS, 'shoots only for the evidence pair')

  const TABLET_DARK: [Size, Theme][] = [[TABLET, 'dark'], [DESK, 'light'], [DESK, 'dark']]
  const BOTH: [Size, Theme][] = [[TABLET, 'light'], ...TABLET_DARK]
  /** from 1024 up Test runs is the table, which sorts from its heads */
  const ready = (size: Size) => (size.w >= 1024 ? '[data-testid="testrun-table-wrap"]' : RUN_ROW)

  for (const [size, theme] of TABLET_DARK) {
    test(`runs, grouped and cases at ${size.w} ${theme}`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, size, theme)
      await go(page, RUNS, ready(size))
      await shot(page, `runs-plain-${size.w}-${theme}`)
      await go(page, `${RUNS}?group_by=verdict%2Clifecycle`, size.w >= 1024 ? '[data-testid="grouped-runs"]' : '[data-testid="grouped-rows"]')
      await shot(page, `runs-grouped-${size.w}-${theme}`)
      await expandGroups(page)
      await shot(page, `runs-grouped-open-${size.w}-${theme}`)
      await go(page, CASES, '[data-testid="pill-muted"]')
      await shot(page, `cases-flat-${size.w}-${theme}`)
      await close()
    })
  }

  for (const [size, theme] of BOTH) {
    test(`empty and filtered-out runs at ${size.w} ${theme}`, async ({ browser, request }) => {
      for (const [key, filter, ready] of [
        ['refused', 'verdict==broken', '.state .state-title'],
        ['nomatch', 'title==no-such-run', 'text=No test runs match this filter'],
      ] as const) {
        const { page, close } = await open(browser, request, size, theme)
        await go(page, `${RUNS}?filter=${encodeURIComponent(filter)}`, ready)
        await shot(page, `runs-${key}-${size.w}-${theme}`)
        await close()
      }
      const { page, close } = await open(browser, request, size, theme)
      await stageEmpty(page)
      await go(page, RUNS, '[data-testid="testruns-empty-upload"]')
      await shot(page, `runs-empty-${size.w}-${theme}`)
      await close()
    })
  }

  for (const [size, theme] of [[TABLET, 'dark'], [DESK, 'dark']] as [Size, Theme][]) {
    test(`unassigned at ${size.w} ${theme}`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, size, theme)
      await go(page, UNASSIGNED, LANE_ROW)
      await shot(page, `unassigned-list-${size.w}-${theme}`)
      await page.locator(LANE_TRIGGER).first().click()
      await expect(page.getByTestId('milestone-pop')).toBeVisible()
      await settle(page)
      await shot(page, `unassigned-picker-${size.w}-${theme}`)
      await close()
    })
  }

  for (const [size, theme] of [[PHONE, 'dark'], [TABLET, 'light'], [TABLET, 'dark'], [DESK, 'light'], [DESK, 'dark']] as [Size, Theme][]) {
    test(`the keyboard path at ${size.w} ${theme}`, async ({ browser, request }) => {
      const { page, close } = await open(browser, request, size, theme)
      if (size.w < 1024) {
        await go(page, RUNS, RUN_ROW)
        await page.getByTestId('testrun-sort-trigger').focus()
        await shot(page, `runs-keyboard-sort-${size.w}-${theme}`)
        await page.keyboard.press('Enter')
        await expect(page.getByTestId('testrun-sort-menu')).toBeVisible()
        await settle(page)
        await shot(page, `runs-keyboard-menu-${size.w}-${theme}`)
      }
      await go(page, UNASSIGNED, LANE_ROW)
      await page.locator(LANE_TRIGGER).first().focus()
      await shot(page, `unassigned-keyboard-focus-${size.w}-${theme}`)
      await page.keyboard.press('Enter')
      await expect(page.getByTestId('milestone-pop')).toBeVisible()
      await settle(page)
      await shot(page, `unassigned-keyboard-picker-${size.w}-${theme}`)
      await close()
    })
  }
})
