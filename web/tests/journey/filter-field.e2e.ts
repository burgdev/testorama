/**
 * filter-field (openspec simplify-filter-field): the filter field on every
 * list, measured where a unit cell cannot lay out. The pins of the design's
 * acceptance table that need a browser: P1 and P2 (the picker inside its
 * card), P3 and P4 (focus costs no height), P5 (one ring), P7 and P8 (a
 * refused filter on the two lists), P11 (the Defects line), P13 and P14 (the
 * syntax verb in the picker's foot), P15 (the landing after the dialog), P16
 * (the cases placeholder), and axe over the picker, the refused state and the
 * line. And the presses on a resting bar (openspec fix-touch-rest, C1 to C3):
 * what is pressed is what answers, the click's own road and not a locator's,
 * which would chase a chip that slid.
 *
 * THE EVIDENCE PAIR (A18, the full form): the one recipe, run unchanged on a
 * build of the change's base and of its tip. Every cell SHOOTS BEFORE IT
 * ASSERTS (on the base it must red and still leave its pictures), and every
 * assertion is soft, so one red does not hide the next measure. The shots are
 * off unless the runner names a directory:
 *   FILTER_SHOTS=<dir> FILTER_SHOTS_SIDE=before|after FILTER_SHOTS_COMMIT=<sha>
 * and FILTER_CLOCK=<ms>, one instant for both sides, where a relative time
 * would tell the two apart (fix-touch-rest). That change's two long lists at
 * the end of their scroll (R7) run under FILTER_SHOTS alone.
 * Each shot logs its side, commit and sha256, and appends one line to
 * <dir>/manifest.jsonl with the edges and heights measured beside it.
 *
 * WRITES: the board cells seed one personal board from a server template and
 * delete it again; nothing else writes.
 */
import { createHash } from 'node:crypto'
import { appendFileSync, mkdirSync, readFileSync } from 'node:fs'
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { test, expect, appReady, filterAtRest } from './helpers'

const PROJECT = 'demo'
const RUNS = `/projects/${PROJECT}/testruns`
const CASES = `/projects/${PROJECT}/testcases`
const DEFECTS = `/projects/${PROJECT}/defects`

const BAR = '[data-testid="tor-filter-bar"]'
const INPUT = '[data-testid="filter-input"]'
const POPOVER = '[data-testid="filter-popover"]'
const LINE = '[data-testid="filter-error"]'

interface Size {
  width: number
  height: number
  touch: boolean
}
const WIDE: Size = { width: 1440, height: 900, touch: false }
const PHONE: Size = { width: 390, height: 844, touch: true }
const SMALL: Size = { width: 360, height: 780, touch: true }
const SIZES = [WIDE, PHONE, SMALL]

type Theme = 'light' | 'dark'

/** the two lists: a filter they refuse, one they read, and the reason's start */
const LISTS = [
  { key: 'runs', path: RUNS, one: 'verdict==failed', refused: 'verdict==broken', reason: /^Invalid value "broken" for field "verdict"/, title: 'Test runs unavailable', long: `verdict==${'x'.repeat(90)}` },
  { key: 'cases', path: CASES, one: 'current_status==failed', refused: 'nofield==1', reason: /^Unknown filter field "nofield"$/, title: 'Test cases unavailable', long: `${'x'.repeat(90)}==1` },
] as const

// ── the shots ────────────────────────────────────────────────────────

const SHOTS = process.env.FILTER_SHOTS ?? ''
const SIDE = process.env.FILTER_SHOTS_SIDE ?? ''
const COMMIT = process.env.FILTER_SHOTS_COMMIT ?? ''

async function shot(page: Page, name: string, measured: Record<string, unknown> = {}): Promise<void> {
  console.log(`measured ${name} ${JSON.stringify(measured)}`)
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  const file = `${SHOTS}/${name}.png`
  // the rail's build stamp tells the two sides apart: written over, as the floors' pairs do
  await page.evaluate(() => document.querySelectorAll('.about dd.tor-mono, .nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair')))
  await page.screenshot({ path: file, animations: 'disabled', caret: 'hide' })
  const sha256 = createHash('sha256').update(readFileSync(file)).digest('hex')
  appendFileSync(`${SHOTS}/manifest.jsonl`, `${JSON.stringify({ side: SIDE, commit: COMMIT, shot: `${name}.png`, sha256, measured })}\n`)
  console.log(`shot ${SIDE}@${COMMIT} ${name}.png ${sha256}`)
}

// ── the measures ─────────────────────────────────────────────────────

/** an element's box edges, rounded to a tenth */
async function box(page: Page, selector: string): Promise<{ top: number; bottom: number; left: number; right: number; height: number; width: number } | null> {
  return page.evaluate((sel) => {
    const el = document.querySelector<HTMLElement>(sel)
    if (!el) return null
    const r = el.getBoundingClientRect()
    const n = (v: number) => Math.round(v * 10) / 10
    return { top: n(r.top), bottom: n(r.bottom), left: n(r.left), right: n(r.right), height: n(r.height), width: n(r.width) }
  }, selector)
}

/** tag the first element that follows the filter and lies under it, so its
 *  top can be read again after the field takes focus */
async function markUnder(page: Page): Promise<void> {
  await page.evaluate(() => {
    const root = document.querySelector('[data-testid="tor-filter"]')!
    const floor = root.getBoundingClientRect().bottom - 0.5
    const under = Array.from(document.querySelectorAll<HTMLElement>('body *')).find((el) => {
      if (root.contains(el) || !(root.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING)) return false
      const r = el.getBoundingClientRect()
      return r.height > 0 && r.width > 0 && r.top >= floor
    })
    under?.setAttribute('data-ff-under', '')
  })
}

async function focusField(page: Page, scope = ''): Promise<void> {
  await page.locator(`${scope} ${INPUT}`.trim()).first().focus()
  await page.waitForTimeout(350)
}

/** the field's height and the top of what stands under it, at rest and focused */
async function restAndFocus(page: Page, name: string): Promise<{ rest: number; focused: number; underRest: number | null; underFocused: number | null }> {
  await markUnder(page)
  const rest = (await box(page, BAR))!.height
  const underRest = (await box(page, '[data-ff-under]'))?.top ?? null
  await shot(page, `${name}-rest`, { field: rest, under: underRest })
  await focusField(page)
  const focused = (await box(page, BAR))!.height
  const underFocused = (await box(page, '[data-ff-under]'))?.top ?? null
  await shot(page, `${name}-focused`, { field: focused, under: underFocused })
  return { rest, focused, underRest, underFocused }
}

/** the picker's parts against the card's inner right edge */
async function frame(page: Page) {
  return page.evaluate(() => {
    const content = document.querySelector<HTMLElement>('[data-testid="filter-popover"]')!
    const card = content.closest<HTMLElement>('.tor-pop') ?? content
    const cs = getComputedStyle(card)
    const c = card.getBoundingClientRect()
    const inner = c.right - parseFloat(cs.borderRightWidth) - parseFloat(cs.paddingRight)
    const past: Record<string, number> = {}
    for (const sel of ['.tfp', '.tfp-search', '.tfp-body', '.tfp-list', '.tfp-row', '.tfp-key', '.tfp-name', '.tfp-type', '.tfp-foot']) {
      const worst = Math.max(0, ...Array.from(card.querySelectorAll<HTMLElement>(sel)).map((el) => el.getBoundingClientRect().right - inner))
      past[sel] = Math.round(worst * 10) / 10
    }
    const list = card.querySelector<HTMLElement>('.tfp-list')
    const nav = card.querySelector<HTMLElement>('.tfp-nav')
    return {
      past,
      card: { left: Math.round(c.left), right: Math.round(c.right), height: Math.round(c.height), width: Math.round(c.width) },
      viewport: document.documentElement.clientWidth,
      doc: document.documentElement.scrollWidth,
      list: list ? { scroll: list.scrollWidth, client: list.clientWidth, width: Math.round(list.getBoundingClientRect().width) } : null,
      nav: nav ? Math.round(nav.getBoundingClientRect().width) : null,
      cutKeys: Array.from(card.querySelectorAll<HTMLElement>('.tfp-key')).filter((k) => k.scrollWidth > k.clientWidth + 1).map((k) => (k.textContent ?? '').trim()),
    }
  })
}

function expectInFrame(f: Awaited<ReturnType<typeof frame>>, cell: string): void {
  for (const [sel, px] of Object.entries(f.past)) {
    expect.soft(px, `${cell}: ${sel} ends at or before the card's inner right edge`).toBeLessThanOrEqual(0.5)
  }
  expect.soft(f.card.right, `${cell}: the card ends inside the gutter`).toBeLessThanOrEqual(f.viewport - 8 + 0.5)
  expect.soft(f.card.left, `${cell}: the card starts inside the viewport`).toBeGreaterThanOrEqual(0)
  expect.soft(f.doc, `${cell}: no sideways scroll on the page`).toBeLessThanOrEqual(f.viewport)
  if (f.list) expect.soft(f.list.scroll, `${cell}: the list does not scroll sideways`).toBe(f.list.client)
}

async function openPicker(page: Page): Promise<void> {
  await expect(async () => {
    if ((await page.locator(POPOVER).count()) === 0) await page.getByTestId('filter-add').first().click()
    await expect(page.locator(POPOVER)).toBeVisible({ timeout: 1_000 })
  }).toPass({ timeout: 10_000 })
  await expect(page.getByTestId('filter-picker-search')).toBeVisible()
  await page.waitForTimeout(400)
}

async function groupKeys(page: Page): Promise<string[]> {
  return page.locator('[data-testid^="filter-picker-nav-"]').evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.testid!.replace('filter-picker-nav-', '')))
}

async function axeSerious(page: Page, include: string, cell: string): Promise<void> {
  const results = await new AxeBuilder({ page }).include(include).analyze()
  const serious = results.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical').map((v) => `${v.impact} ${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)
  console.log(`axe ${cell}: serious/critical ${serious.length}, all ${results.violations.length}`)
  expect.soft(serious, `${cell}: axe serious or critical`).toEqual([])
}

/** walk out from the control's centre while the point resolves inside it */
async function hitHeight(page: Page, selector: string): Promise<{ height: number; topY: number; cx: number }> {
  return page.evaluate((sel) => {
    const el = document.querySelector<HTMLElement>(sel)!
    const r = el.getBoundingClientRect()
    const cx = r.left + r.width / 2
    const cy = r.top + r.height / 2
    const inside = (y: number) => {
      const at = document.elementFromPoint(cx, y)
      return !!at && (at === el || el.contains(at))
    }
    let up = 0
    while (up < 60 && inside(cy - up - 1)) up++
    let down = 0
    while (down < 60 && inside(cy + down + 1)) down++
    return { height: up + down + 1, topY: cy - up + 1, cx }
  }, selector)
}

async function settled(page: Page, path: string): Promise<void> {
  await page.goto(path)
  await appReady(page)
  await expect(page.locator(BAR).first()).toBeVisible()
  // never `networkidle`: the live event stream holds a request open
  await page.waitForLoadState('load')
  await page.waitForTimeout(800)
}

async function reportTestsTab(page: Page): Promise<void> {
  const list = await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)
  const runs = ((await list.json()) as { data: { id: string; title?: string }[] }).data
  const run = runs.find((r) => /Nightly regression/.test(r.title ?? '')) ?? runs[1]!
  await page.goto(`${RUNS}/${run.id}`)
  await appReady(page)
  await page.getByRole('tab', { name: 'Tests' }).click()
  await expect(page.locator(BAR).first()).toBeVisible()
  await page.waitForTimeout(500)
}

function cell(size: Size, theme: Theme, body: () => void): void {
  test.describe(`${theme} at ${size.width}${size.touch ? ' touch' : ''}`, () => {
    test.use({
      viewport: { width: size.width, height: size.height },
      hasTouch: size.touch,
      isMobile: size.touch,
      colorScheme: theme,
      reducedMotion: 'reduce',
    })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: theme })
      await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), theme)
    })
    body()
  })
}

// ── P3, P16: the empty field ─────────────────────────────────────────

for (const size of SIZES) {
  cell(size, 'light', () => {
    for (const list of LISTS) {
      test(`P3 P16 ${list.key}: an empty field is 32 px at rest and focused and nothing under it moves (${size.width})`, async ({ page, clean }) => {
        const at = `${list.key}@${size.width}`
        await settled(page, list.path)
        const placeholder = await page.locator(INPUT).first().evaluate((el: HTMLInputElement) => {
          const cs = getComputedStyle(el)
          const ctx = document.createElement('canvas').getContext('2d')!
          ctx.font = `${cs.fontWeight} ${cs.fontSize} ${cs.fontFamily}`
          const room = el.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight)
          return { text: el.placeholder, needs: Math.ceil(ctx.measureText(el.placeholder).width), room: Math.floor(room) }
        })
        const m = await restAndFocus(page, `empty-${list.key}-${size.width}-light`)
        expect.soft(m.rest, `${at}: the field at rest`).toBe(32)
        expect.soft(m.focused, `${at}: the field focused`).toBe(32)
        expect.soft(m.underFocused, `${at}: what stands under the bar does not move`).toBe(m.underRest)
        console.log(`placeholder ${at}: ${JSON.stringify(placeholder)}`)
        if (list.key === 'cases') {
          expect.soft(placeholder.text, `${at}: the cases placeholder`).toBe('Search: words, milestone:v1.2')
          expect.soft(placeholder.needs, `${at}: the cases placeholder is read whole`).toBeLessThanOrEqual(placeholder.room)
        }
        clean(`empty ${at}`)
      })
    }

    test(`P3 an empty field is 32 px at rest and focused on Defects and a test run's Tests tab (${size.width})`, async ({ page, clean }) => {
      for (const surface of ['defects', 'report'] as const) {
        const at = `${surface}@${size.width}`
        if (surface === 'defects') await settled(page, DEFECTS)
        else await reportTestsTab(page)
        const m = await restAndFocus(page, `extra-empty-${surface}-${size.width}-light`)
        expect.soft(m.rest, `${at}: the field at rest`).toBe(32)
        expect.soft(m.focused, `${at}: the field focused`).toBe(32)
        expect.soft(m.underFocused, `${at}: what stands under the bar does not move`).toBe(m.underRest)
      }
      clean(`empty field, defects and report, ${size.width}`)
    })
  })
}

// ── P1, P2: the picker inside its card ───────────────────────────────

for (const theme of ['light', 'dark'] as const) {
  for (const size of theme === 'light' ? SIZES : [WIDE, PHONE]) {
    cell(size, theme, () => {
      for (const list of LISTS) {
        test(`P1 P2 ${list.key}: the open picker lies inside its card, every group (${theme} ${size.width})`, async ({ page, clean }) => {
          const at = `${list.key}@${size.width} ${theme}`
          await settled(page, list.path)
          await openPicker(page)
          const first = await frame(page)
          await shot(page, `picker-${list.key}-${size.width}-${theme}`, first)
          await axeSerious(page, POPOVER, `picker ${at}`)
          for (const group of await groupKeys(page)) {
            await page.getByTestId(`filter-picker-nav-${group}`).click()
            const f = await frame(page)
            console.log(`frame ${at} ${group} ${JSON.stringify(f)}`)
            expectInFrame(f, `${at} ${group}`)
            if (size.width === 390 && list.key === 'runs') {
              expect.soft(f.cutKeys, `${at} ${group}: no key is cut`).toEqual([])
              expect.soft(f.list?.width ?? 999, `${at} ${group}: the list gets the room`).toBeGreaterThanOrEqual(200)
            }
          }
          clean(`picker ${at}`)
        })
      }

      if (theme === 'light') {
        test(`P1 the open picker lies inside its card on Defects and a test run's Tests tab (${size.width})`, async ({ page, clean }) => {
          for (const surface of ['defects', 'report'] as const) {
            const at = `${surface}@${size.width}`
            if (surface === 'defects') await settled(page, DEFECTS)
            else await reportTestsTab(page)
            await openPicker(page)
            await shot(page, `extra-picker-${surface}-${size.width}-light`, await frame(page))
            for (const group of await groupKeys(page)) {
              await page.getByTestId(`filter-picker-nav-${group}`).click()
              const f = await frame(page)
              console.log(`frame ${at} ${group} ${JSON.stringify(f)}`)
              expectInFrame(f, `${at} ${group}`)
            }
            await page.keyboard.press('Escape')
          }
          clean(`picker, defects and report, ${size.width}`)
        })
      }
    })
  }
}

// ── P4: conditions share the last line with the input ────────────────

/** the conditions' boxes the input row's own box lies over, in a bar that does
 *  not scroll (at its three-line cap the pinned row lies over the rest by law) */
async function coveredChips(page: Page) {
  return page.evaluate(() => {
    const bar = document.querySelector('[data-testid="tor-filter-bar"]')!
    if (bar.scrollHeight > bar.clientHeight + 1) return 0
    const row = bar.querySelector('.inputrow')!.getBoundingClientRect()
    return Array.from(bar.querySelectorAll('.torf-tokens > *, .tok.add')).filter((el) => {
      const r = el.getBoundingClientRect()
      return r.width > 0 && r.left < row.right - 0.5 && r.right > row.left + 0.5 && r.top < row.bottom - 0.5 && r.bottom > row.top + 0.5
    }).length
  })
}

for (const size of SIZES) {
  cell(size, 'light', () => {
    for (const list of LISTS) {
      test(`P4 ${list.key}: one condition, at rest and focused (${size.width})`, async ({ page, clean }) => {
        const at = `${list.key}@${size.width}`
        await settled(page, `${list.path}?filter=${encodeURIComponent(list.one)}`)
        const restingPlaceholder = await page.locator(INPUT).first().getAttribute('placeholder')
        const nameRest = await page.locator(INPUT).first().getAttribute('aria-label')
        const m = await restAndFocus(page, `condition-${list.key}-${size.width}-light`)
        expect.soft(restingPlaceholder ?? '', `${at}: no placeholder beside a condition at rest`).toBe('')
        expect.soft(await page.locator(INPUT).first().getAttribute('aria-label'), `${at}: one accessible name`).toBe(nameRest)
        expect.soft(nameRest, `${at}: the input is named`).toBeTruthy()
        expect.soft(m.rest, `${at}: the field at rest`).toBe(32)
        // under a finger a line is 44 and the field stands 46 at one: a condition
        // and the input take two lines where they do not share one (openspec
        // fix-touch-floors-rest, R7): 90
        expect.soft(m.focused, `${at}: one condition makes two lines at most`).toBeLessThanOrEqual(size.touch ? 90 : 60)
        // runs' bar has the room; the cases list pane, like Defects', does not
        if (size.width === 1440 && list.key === 'runs') expect.soft(m.focused, `${at}: the input stands beside the condition`).toBe(32)
        expect.soft(await coveredChips(page), `${at}: the input row covers no condition`).toBe(0)
        expect.soft(m.underFocused, `${at}: the list under the bar does not move`).toBe(m.underRest)
        clean(`one condition ${at}`)
      })
    }

    test(`P4 runs: three conditions stay within three lines (${size.width})`, async ({ page, clean }) => {
      await settled(page, `${RUNS}?filter=${encodeURIComponent('verdict==failed;branch==main;lifecycle==finished')}`)
      const m = await restAndFocus(page, `extra-three-runs-${size.width}-light`)
      // under a finger the lines stand 20 px apart, so three are 134 and do not
      // scroll (openspec fix-touch-floors-rest, R7); with a mouse 88, three lines
      // of 28, the input row pinned over the rest
      expect.soft(m.focused, `three@${size.width}: at most three lines`).toBeLessThanOrEqual(size.touch ? 134 : 88)
      expect.soft(m.underFocused, `three@${size.width}: the list under the bar does not move`).toBe(m.underRest)
      expect.soft(await coveredChips(page), `three@${size.width}: the input row covers no condition`).toBe(0)
      clean(`three conditions ${size.width}`)
    })
  })
}

// ── P5: one ring ─────────────────────────────────────────────────────

for (const theme of ['light', 'dark'] as const) {
  cell(WIDE, theme, () => {
    test(`P5 the focused field shows one ring (${theme}), and an outline under forced colours`, async ({ page, clean }) => {
      await settled(page, RUNS)
      const read = () => page.evaluate(() => {
        const input = document.querySelector<HTMLInputElement>('[data-testid="filter-input"]')!
        const bar = document.querySelector<HTMLElement>('[data-testid="tor-filter-bar"]')!
        const probe = document.createElement('div')
        probe.style.color = 'var(--color-focus-ring)'
        document.body.append(probe)
        const ring = getComputedStyle(probe).color
        probe.remove()
        return { outline: getComputedStyle(input).outlineStyle, border: getComputedStyle(bar).borderTopColor, ring }
      })
      // by keyboard: from the add verb one Tab reaches the input
      await page.getByTestId('filter-add').focus()
      await page.keyboard.press('Tab')
      await expect(page.locator(INPUT).first()).toBeFocused()
      await page.waitForTimeout(350)
      const normal = await read()
      console.log(`ring ${theme} ${JSON.stringify(normal)}`)
      expect.soft(normal.border, `${theme}: the frame carries the ring`).toBe(normal.ring)
      expect.soft(normal.outline, `${theme}: the input draws none`).toBe('none')
      await page.emulateMedia({ colorScheme: theme, forcedColors: 'active' })
      const forced = await read()
      console.log(`ring ${theme} forced ${JSON.stringify(forced)}`)
      expect.soft(forced.outline, `${theme}: forced colours show a system outline`).not.toBe('none')
      clean(`ring ${theme}`)
    })
  })
}

// ── P7: a filter the server cannot read ──────────────────────────────

/** every surviving piece of the filter before is one read */
async function expectRefused(page: Page, list: (typeof LISTS)[number], at: string): Promise<void> {
  const state = page.getByRole('alert').filter({ has: page.locator('.state-title') })
  await expect.soft(state.locator('.state-title'), `${at}: the title`).toHaveText('This filter cannot be read', { timeout: 4_000 })
  await expect.soft(state.locator('.state-hint'), `${at}: the server's reason`).toHaveText(list.reason, { timeout: 1_000 })
  await expect.soft(state.getByRole('button', { name: 'Edit filter' }), `${at}: Edit filter`).toBeVisible({ timeout: 1_000 })
  await expect.soft(state.getByRole('button', { name: 'Clear filter' }), `${at}: Clear filter`).toBeVisible({ timeout: 1_000 })
  await expect.soft(state.getByRole('button', { name: 'Retry' }), `${at}: no Retry`).toHaveCount(0, { timeout: 1_000 })
  await expect.soft(page.getByTestId('stale-note'), `${at}: no could-not-refresh note`).toHaveCount(0, { timeout: 1_000 })
  if (list.key === 'runs') {
    await expect.soft(page.locator('[data-testid="testrun-table"] tr.row, [data-testid="testrun-list"] li'), `${at}: no row`).toHaveCount(0, { timeout: 1_000 })
    await expect.soft(page.getByTestId('tor-page-header-count'), `${at}: no count`).toHaveCount(0, { timeout: 1_000 })
    const csv = page.getByTestId('export-csv')
    if (await csv.count()) await expect.soft(csv, `${at}: Export is disabled`).toBeDisabled({ timeout: 1_000 })
    else {
      await page.getByTestId('testruns-toolbar-more').click()
      await expect.soft(page.getByTestId('more-csv'), `${at}: Export is disabled in the menu`).toBeDisabled({ timeout: 1_000 })
      await page.keyboard.press('Escape')
    }
  } else {
    await expect.soft(page.getByTestId('cases-list'), `${at}: no row`).toHaveCount(0, { timeout: 1_000 })
    await expect.soft(page.getByTestId('tor-pane-header-count'), `${at}: no count`).toHaveCount(0, { timeout: 1_000 })
    await expect.soft(page.locator('[data-testid^="case-status-"]'), `${at}: no status count`).toHaveCount(0, { timeout: 1_000 })
    if (page.viewportSize()!.width < 1024) {
      await page.getByTestId('cases-overview-btn').click()
      await page.waitForTimeout(400)
    }
    await expect.soft(page.getByText('No overview for this filter'), `${at}: the overview says so`).toBeVisible({ timeout: 1_000 })
    await expect.soft(page.getByText('It returns when the filter can be read.'), `${at}: and when it returns`).toBeVisible({ timeout: 1_000 })
    await expect.soft(page.getByTestId('case-overview-pane'), `${at}: no overview of a result`).toHaveCount(0, { timeout: 1_000 })
    if (page.viewportSize()!.width < 1024) {
      await page.keyboard.press('Escape')
      await page.waitForTimeout(400)
    }
  }
}

async function typeFilter(page: Page, text: string): Promise<void> {
  const input = page.locator(INPUT).first()
  await input.focus()
  await input.fill(text)
  const answered = page.waitForResponse((r) => r.status() === 400 && /filter=/.test(r.url()), { timeout: 8_000 }).catch(() => null)
  await input.press('Enter')
  await answered
  await input.blur()
  await page.waitForTimeout(600)
}

for (const theme of ['light', 'dark'] as const) {
  for (const size of theme === 'light' ? SIZES : [WIDE, PHONE]) {
    cell(size, theme, () => {
      for (const list of LISTS) {
        test(`P7 ${list.key}: a refused filter in the address and typed over a loaded list reads one state (${theme} ${size.width})`, async ({ page }) => {
          test.setTimeout(60_000)
          const at = `${list.key}@${size.width} ${theme}`
          await settled(page, `${list.path}?filter=${encodeURIComponent(list.refused)}`)
          await shot(page, `refused-address-${list.key}-${size.width}-${theme}`)
          await expectRefused(page, list, `${at} address`)
          if (await page.locator('.state .state-title').count()) await axeSerious(page, '.state', `refused ${at}`)

          await settled(page, list.path)
          await typeFilter(page, list.refused)
          await shot(page, `refused-typed-${list.key}-${size.width}-${theme}`)
          await expectRefused(page, list, `${at} typed`)

          // a 90-character value or field name: the reason wraps inside its box
          await settled(page, `${list.path}?filter=${encodeURIComponent(list.long)}`)
          await shot(page, `refused-long-${list.key}-${size.width}-${theme}`)
          const reason = page.getByRole('alert').filter({ has: page.locator('.state-title') }).locator('.state-hint')
          await expect.soft(reason, `${at} long: the reason names it`).toContainText('x'.repeat(90), { timeout: 4_000 })
          if (await reason.count()) {
            const edges = await reason.evaluate((el) => {
              const text = document.createRange()
              text.selectNodeContents(el)
              const lines = Array.from(text.getClientRects())
              const box = el.getBoundingClientRect()
              return { left: Math.min(...lines.map((r) => r.left)), right: Math.max(...lines.map((r) => r.right)), boxLeft: box.left, boxRight: box.right, viewport: document.documentElement.clientWidth }
            })
            console.log(`reason ${at} long ${JSON.stringify(edges)}`)
            expect.soft(edges.left, `${at} long: the reason starts inside the box`).toBeGreaterThanOrEqual(Math.max(0, edges.boxLeft) - 0.5)
            expect.soft(edges.right, `${at} long: the reason ends inside the box`).toBeLessThanOrEqual(Math.min(edges.viewport, edges.boxRight) + 0.5)
          }
        })
      }
    })
  }
}

// ── P8: the two verbs ────────────────────────────────────────────────

for (const size of [WIDE, PHONE]) {
  cell(size, 'light', () => {
    for (const list of LISTS) {
      test(`P8 ${list.key}: Edit focuses the field; Clear keeps what stands under other keys; the landing follows the key, not the pointer (${size.width})`, async ({ page }) => {
        const at = `${list.key}@${size.width}`
        const kept = list.key === 'runs' ? { key: 'group_by', value: 'branch' } : { key: 'flaky', value: '1' }
        const path = `${list.path}?filter=${encodeURIComponent(list.refused)}&saved=sf_gone&${kept.key}=${kept.value}`
        const query = () => new URL(page.url()).searchParams
        const input = page.locator(INPUT).first()

        await settled(page, path)
        await page.getByRole('button', { name: 'Edit filter' }).click({ timeout: 4_000 })
        await expect.soft(input, `${at}: Edit lands on the input`).toBeFocused()
        expect.soft(query().get('filter'), `${at}: Edit changes nothing`).toBe(list.refused)

        await settled(page, path)
        const clear = page.getByRole('button', { name: 'Clear filter' })
        if (size.touch) await clear.tap()
        else await clear.click()
        await expect.poll(() => query().get('filter'), { message: `${at}: filter leaves`, timeout: 4_000 }).toBeNull()
        expect.soft(query().get('saved'), `${at}: saved leaves`).toBeNull()
        expect.soft(query().get(kept.key), `${at}: ${kept.key} stays`).toBe(kept.value)
        await page.waitForTimeout(400)
        await expect.soft(input, `${at}: a pointer Clear focuses nothing`).not.toBeFocused()
        await expect.soft(page.locator('.state .state-title'), `${at}: the rows return`).toHaveCount(0)

        await settled(page, path)
        await page.getByRole('button', { name: 'Clear filter' }).focus()
        await page.keyboard.press('Enter')
        await expect.poll(() => query().get('filter'), { message: `${at}: filter leaves by key`, timeout: 4_000 }).toBeNull()
        await page.waitForTimeout(400)
        await expect.soft(input, `${at}: a keyboard Clear lands on the input`).toBeFocused()
      })
    }
  })
}

// ── P11: the Defects line ────────────────────────────────────────────

const REFUSED_DEFECTS = `${DEFECTS}?filter=${encodeURIComponent('status==nope')}`

async function lineFacts(page: Page) {
  return page.evaluate(() => {
    const line = document.querySelector<HTMLElement>('[data-testid="filter-error"]')!
    const bar = document.querySelector<HTMLElement>('[data-testid="tor-filter-bar"]')!
    const quick = document.querySelector<HTMLElement>('.tor-filter-bar-quick')
    const l = line.getBoundingClientRect()
    const b = bar.getBoundingClientRect()
    const n = (v: number) => Math.round(v * 10) / 10
    return { lineTop: n(l.top), lineBottom: n(l.bottom), fieldBottom: n(b.bottom), field: n(b.height), quickTop: quick ? n(quick.getBoundingClientRect().top) : null, text: (line.textContent ?? '').replace(/\s+/g, ' ').trim() }
  })
}

for (const size of SIZES) {
  cell(size, 'light', () => {
    test(`P11 Defects: the refused line reads the title, the reason and both verbs and covers nothing, focused or not (${size.width})`, async ({ page }) => {
      const at = `defects@${size.width}`
      await settled(page, REFUSED_DEFECTS)
      await expect(page.locator(LINE)).toBeVisible()
      const rest = await lineFacts(page)
      await focusField(page)
      const focused = await lineFacts(page)
      await shot(page, `refused-focused-defects-${size.width}-light`, { rest, focused })
      await axeSerious(page, LINE, `line ${at}`)
      for (const [name, m] of [['rest', rest], ['focused', focused]] as const) {
        expect.soft(m.lineTop, `${at} ${name}: the line stands under the field`).toBeGreaterThanOrEqual(m.fieldBottom - 0.5)
        if (m.quickTop !== null) expect.soft(m.quickTop, `${at} ${name}: the quick row stands under the line`).toBeGreaterThanOrEqual(m.lineBottom - 0.5)
      }
      expect.soft(rest.text, `${at}: the words`).toMatch(/^This filter cannot be read\. Invalid value "nope" for field "status" \(want one of [a-z|]+\) near "nope" /)
      await expect.soft(page.locator(LINE).getByRole('button', { name: 'Edit filter' })).toBeVisible({ timeout: 1_000 })
      await expect.soft(page.locator(LINE).getByRole('button', { name: 'Clear filter' })).toBeVisible({ timeout: 1_000 })
    })
  })
}

for (const size of [WIDE, PHONE]) {
  cell(size, 'light', () => {
    test(`P11 Defects: both verbs act on the first press from the resting field, and a keyboard Clear lands on the input (${size.width})`, async ({ page }) => {
      const at = `defects@${size.width}`
      const input = page.locator(INPUT).first()
      const query = () => new URL(page.url()).searchParams
      /** button down, a pause, the verb's top read again, button up */
      const press = async (name: string) => {
        const verb = page.locator(LINE).getByRole('button', { name })
        const b = (await verb.boundingBox({ timeout: 4_000 }))!
        await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2)
        await page.mouse.down()
        await page.waitForTimeout(250)
        const held = (await verb.boundingBox())!
        expect.soft(Math.round(held.y), `${at}: ${name} does not move while the button is held`).toBe(Math.round(b.y))
        await page.mouse.up()
      }

      await settled(page, REFUSED_DEFECTS)
      await press('Edit filter')
      await expect.soft(input, `${at}: Edit lands on the input`).toBeFocused()

      if (size.touch) {
        await settled(page, REFUSED_DEFECTS)
        await page.locator(LINE).getByRole('button', { name: 'Edit filter' }).tap()
        await expect.soft(input, `${at}: Edit by tap`).toBeFocused()
        await settled(page, REFUSED_DEFECTS)
        await page.locator(LINE).getByRole('button', { name: 'Clear filter' }).tap()
        await expect.poll(() => query().get('filter'), { message: `${at}: Clear by tap`, timeout: 4_000 }).toBeNull()
      }

      await settled(page, REFUSED_DEFECTS)
      await press('Clear filter')
      await expect.poll(() => query().get('filter'), { message: `${at}: Clear removes the filter`, timeout: 4_000 }).toBeNull()
      await expect.soft(page.locator(LINE), `${at}: the line leaves`).toHaveCount(0)
      await page.waitForTimeout(400)
      await expect.soft(input, `${at}: a pointer Clear focuses nothing`).not.toBeFocused()

      await settled(page, REFUSED_DEFECTS)
      await page.locator(LINE).getByRole('button', { name: 'Clear filter' }).focus()
      await page.keyboard.press('Enter')
      await expect.poll(() => query().get('filter'), { message: `${at}: Clear by Enter`, timeout: 4_000 }).toBeNull()
      await page.waitForTimeout(400)
      await expect.soft(input, `${at}: Clear by Enter lands on the input`).toBeFocused()
    })
  })
}

// ── P3 on a board's Filter popover ───────────────────────────────────

/** seed one personal board from a server template, run, delete it */
async function withBoard(base: string, body: (id: string) => Promise<void>): Promise<void> {
  const api = `${base}/api/v1/projects/${PROJECT}/dashboards`
  const templates = (await (await fetch(`${api}/templates`)).json()) as { data: { key: string; doc: unknown }[] }
  const t = templates.data.find((x) => x.key === 'last-test-runs')!
  const created = (await (await fetch(api, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ name: 'filter-field fixture', scope: 'personal', doc: t.doc }),
  })).json()) as { data: { id: string } }
  try {
    await body(created.data.id)
  } finally {
    await fetch(`${api}/${created.data.id}`, { method: 'DELETE' })
  }
}

for (const size of [WIDE, PHONE]) {
  cell(size, 'light', () => {
    test(`P3 a board's Filter popover: the buttons under the field do not move on focus (${size.width})`, async ({ page, baseURL }) => {
      const at = `board@${size.width}`
      await withBoard(baseURL!, async (id) => {
        await settled(page, `/projects/${PROJECT}/dashboards/${id}`).catch(() => {})
        await page.getByTestId('filter-adhoc-trigger').click()
        const pop = '.adhoc-pop'
        await expect(page.locator(pop)).toBeVisible()
        await page.waitForTimeout(500)
        await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
        await page.waitForTimeout(350)
        const rest = { field: (await box(page, `${pop} ${BAR}`))!.height, apply: (await box(page, '[data-testid="filter-apply"]'))!.top }
        await shot(page, `popover-board-${size.width}-light-rest`, rest)
        await focusField(page, pop)
        const focused = { field: (await box(page, `${pop} ${BAR}`))!.height, apply: (await box(page, '[data-testid="filter-apply"]'))!.top }
        await shot(page, `popover-board-${size.width}-light-focused`, focused)
        expect.soft(rest.field, `${at}: the field at rest`).toBe(32)
        expect.soft(focused.field, `${at}: the field focused`).toBe(32)
        expect.soft(focused.apply, `${at}: Apply does not move`).toBe(rest.apply)
        // the block frame carries the one ring here (R3): the input draws none
        const ring = await page.evaluate((sel) => {
          const probe = document.createElement('div')
          probe.style.color = 'var(--color-focus-ring)'
          document.body.append(probe)
          const want = getComputedStyle(probe).color
          probe.remove()
          return { border: getComputedStyle(document.querySelector<HTMLElement>(sel)!).borderTopColor, want }
        }, `${pop} ${BAR}`)
        expect.soft(ring.border, `${at}: the frame carries the ring`).toBe(ring.want)
      })
    })
  })
}

// ── P13, P14: the syntax verb in the picker's foot ───────────────────

const HELP = '[data-testid="filter-picker-help"]'

for (const size of [WIDE, PHONE]) {
  cell(size, 'light', () => {
    test(`P13 the syntax verb is the walk's last stop, opens the help and hands focus back to the input (${size.width})`, async ({ page, clean }) => {
      const at = `help@${size.width}`
      await settled(page, RUNS)
      await openPicker(page)
      await expect(page.locator(HELP), `${at}: the verb is in the foot`).toHaveText('Filter syntax', { timeout: 4_000 })
      const navRows = await page.locator('[data-testid^="filter-picker-nav-"]').count()
      await page.getByTestId('filter-picker-search').focus()
      for (let i = 0; i <= navRows; i++) await page.keyboard.press('Tab')
      await expect.soft(page.locator(HELP), `${at}: the verb follows the nav rows`).toBeFocused()

      if (size.touch) {
        const hit = await hitHeight(page, HELP)
        console.log(`${at}: the verb hits ${hit.height} px tall`)
        expect.soft(hit.height, `${at}: 44 px tall by touch`).toBeGreaterThanOrEqual(44)
        await page.touchscreen.tap(hit.cx, hit.topY)
      } else {
        await page.keyboard.press('Enter')
      }
      const dialog = page.getByTestId('filter-help-dialog')
      await expect(dialog, `${at}: the help opens`).toBeVisible()
      await expect(page.locator(POPOVER), `${at}: the picker closed`).toHaveCount(0)
      await page.keyboard.press('Escape')
      await expect(dialog).toHaveCount(0)
      await expect.soft(page.locator(INPUT).first(), `${at}: Escape lands on the input`).toBeFocused()

      // the value step carries no verb
      await openPicker(page)
      await page.getByTestId('filter-picker-search').press('Enter')
      await expect(page.getByTestId('filter-value-commit')).toBeVisible()
      await expect.soft(page.locator(HELP), `${at}: none in the value step`).toHaveCount(0)
      await page.keyboard.press('Escape')
      await expect(page.locator(POPOVER)).toHaveCount(0)

      // nor the picker inside the expand dialog
      await focusField(page)
      await page.keyboard.press('Control+Shift+F')
      const expand = page.getByTestId('filter-dialog')
      await expect(expand).toBeVisible()
      await expand.getByTestId('filter-add').click()
      await expect(expand.getByTestId('filter-picker-search')).toBeVisible()
      await expect.soft(expand.locator(HELP), `${at}: none inside the dialog`).toHaveCount(0)
      clean(at)
    })

    test(`P14 a full card is no taller than one without a foot (${size.width})`, async ({ page, clean }) => {
      const at = `card@${size.width}`
      await settled(page, CASES)
      await openPicker(page)
      /** the tallest group's card against its parts without a foot: the search
       *  row, one gap, the list's cap, the card's padding and border */
      const tallest = async () => {
        let worst = { group: '', height: 0, overflow: 0, limit: 0 }
        for (const group of await groupKeys(page)) {
          await page.getByTestId(`filter-picker-nav-${group}`).click()
          const m = await page.evaluate(() => {
            const content = document.querySelector<HTMLElement>('[data-testid="filter-popover"]')!
            const card = content.closest<HTMLElement>('.tor-pop') ?? content
            const cs = getComputedStyle(card)
            const tfp = getComputedStyle(card.querySelector<HTMLElement>('.tfp')!)
            const list = card.querySelector<HTMLElement>('.tfp-list')!
            const probe = document.createElement('div')
            probe.style.height = 'var(--tor-filter-picker-max-h)'
            card.append(probe)
            const cap = probe.getBoundingClientRect().height
            probe.remove()
            const limit = card.querySelector<HTMLElement>('.tfp-search')!.getBoundingClientRect().height + parseFloat(tfp.rowGap) + cap
              + parseFloat(cs.paddingTop) + parseFloat(cs.paddingBottom) + parseFloat(cs.borderTopWidth) + parseFloat(cs.borderBottomWidth)
            // the layout height: the enter motion's scale is no part of it
            return { height: card.offsetHeight, overflow: list.scrollHeight - list.clientHeight, limit: Math.round(limit) }
          })
          if (m.height - m.limit > worst.height - worst.limit || !worst.group) worst = { group, ...m }
        }
        return worst
      }
      const real = await tallest()
      console.log(`${at}: tallest ${JSON.stringify(real)}`)
      await shot(page, `extra-card-cases-${size.width}-light`, real)
      expect.soft(real.height, `${at}: no taller than before the foot`).toBeLessThanOrEqual(real.limit + 1)
      // a cap every group overflows, so the foot's share is read at every width
      await page.addStyleTag({ content: ':root { --tor-filter-picker-max-h: 200px !important; }' })
      const capped = await tallest()
      console.log(`${at}: tallest under a 200 px cap ${JSON.stringify(capped)}`)
      expect.soft(capped.overflow, `${at}: the list fills the cap`).toBeGreaterThan(0)
      expect.soft(capped.height, `${at}: a full card is no taller than before the foot`).toBeLessThanOrEqual(capped.limit + 1)
      clean(at)
    })
  })
}

// ── P15: the filter emptied inside the dialog ────────────────────────

cell(WIDE, 'light', () => {
  test('P15 the filter emptied in the dialog: focus lands on the input, never the body', async ({ page, clean }) => {
    await settled(page, `${RUNS}?filter=${encodeURIComponent('verdict==failed')}`)
    await page.getByTestId('filter-expand').click()
    const dialog = page.getByTestId('filter-dialog')
    await expect(dialog).toBeVisible()
    await dialog.getByRole('button', { name: 'Remove value failed from verdict' }).click()
    await dialog.getByTestId('filter-dialog-apply').click()
    await expect(dialog).toHaveCount(0)
    await expect(page.getByTestId('filter-expand'), 'the button that opened it is gone').toHaveCount(0, { timeout: 4_000 })
    await page.waitForTimeout(500)
    await expect(page.locator(INPUT).first(), 'focus is on the input').toBeFocused()
    clean('dialog landing')
  })
})

// ── C1, C2, C3: a press on a resting condition (fix-touch-rest) ──────

const MOUSE_PHONE: Size = { width: 390, height: 844, touch: false }
const CONDITION = 'title==checkout'
const OTHER = 'verdict==failed'
const NAME = `${BAR} [aria-label="Edit condition title ="]`
const OTHER_NAME = `${BAR} [aria-label="Edit condition verdict ="]`
const VALUE = `${BAR} [aria-label="Edit value checkout of title"]`
const CROSS = `${BAR} [aria-label="Remove value checkout from title"]`
const VALUE_EDIT = '[data-testid="filter-value-edit"]'
const SORT_MENU = '[data-testid="testrun-sort-menu"]'

/** both sides of the pair read one instant */
async function pinned(page: Page): Promise<void> {
  if (process.env.FILTER_CLOCK) await page.clock.setFixedTime(Number(process.env.FILTER_CLOCK))
}

const filtered = (filter: string) => `${RUNS}?filter=${encodeURIComponent(filter)}`
const filterOf = (page: Page) => new URL(page.url()).searchParams.get('filter') ?? ''

/** the list at a filter, its bar at rest */
async function resting(page: Page, filter: string): Promise<void> {
  await pinned(page)
  await settled(page, filtered(filter))
  await filterAtRest(page)
}

/** a point of what is pressed, as it stands now: `from` px inside its left
 *  edge, from its right edge when negative, its middle when absent */
async function point(page: Page, selector: string, from?: number): Promise<{ x: number; y: number }> {
  const r = (await box(page, selector))!
  const x = from === undefined ? r.left + r.width / 2 : from < 0 ? r.right + from : r.left + from
  return { x, y: r.top + r.height / 2 }
}

/** the pointer down at one point of the SCREEN, held as a hand holds it */
async function down(page: Page, at: { x: number; y: number }): Promise<void> {
  await page.mouse.move(at.x, at.y)
  await page.mouse.down()
  await page.waitForTimeout(80)
}

/** down and up at that one point, wherever the bar has slid to in between */
async function press(page: Page, at: { x: number; y: number }): Promise<void> {
  await down(page, at)
  await page.mouse.up()
  await page.waitForTimeout(500)
}

/** what axe reads on the screen a shot shows, for the pair's manifest alone */
async function axeLines(page: Page): Promise<string[]> {
  if (!SHOTS) return []
  return (await new AxeBuilder({ page }).analyze()).violations.map((v) => `${v.impact}:${v.id}(${v.nodes.length}) ${v.nodes.map((n) => n.target.join(' ')).join(' | ')}`)
}

const onPage = (page: Page) => page.evaluate(() => document.activeElement === document.body)

for (const theme of ['light', 'dark'] as const) {
  for (const size of [WIDE, MOUSE_PHONE]) {
    cell(size, theme, () => {
      for (const c of [
        { name: 'alone', filter: CONDITION, left: '' },
        { name: 'beside a second', filter: `${CONDITION};${OTHER}`, left: OTHER },
      ]) {
        test(`C1 one click on the cross removes the condition, ${c.name} (${size.width})`, async ({ page, clean }) => {
          const at = `C1 ${c.name}@${size.width} ${theme}`
          await resting(page, c.filter)
          await press(page, await point(page, CROSS))
          await shot(page, `c1-cross-${c.left ? 'two' : 'one'}-${size.width}-${theme}`, { filter: filterOf(page), name: await box(page, NAME), axe: await axeLines(page) })
          expect.soft(filterOf(page), `${at}: the condition has left the address`).toBe(c.left)
          await expect.soft(page.locator(NAME), `${at}: the condition has left the bar`).toHaveCount(0)
          await expect.soft(page.locator(BAR).first(), `${at}: the bar stays at rest`).not.toHaveClass(/\bediting\b/)
          expect.soft(await onPage(page), `${at}: the focus is on the page`).toBe(true)
          // the bar stays at rest, so the +N count is taken again there: at
          // 390 the second condition stood behind it before the click
          if (c.left) {
            await expect.soft(page.locator(OTHER_NAME), `${at}: the condition left is shown`).toBeVisible({ timeout: 2_000 })
            await expect.soft(page.getByTestId('filter-overflow'), `${at}: nothing is counted as hidden`).toHaveCount(0, { timeout: 2_000 })
          }
          clean(at)
        })
      }

      test(`C2 a press 4 px inside the left edge of the name opens its card (${size.width})`, async ({ page, clean }) => {
        const at = `C2 name@${size.width} ${theme}`
        await resting(page, CONDITION)
        await press(page, await point(page, NAME, 4))
        await shot(page, `c2-name-${size.width}-${theme}`, { card: await box(page, POPOVER), name: await box(page, NAME), axe: await axeLines(page) })
        await expect.soft(page.locator(POPOVER), `${at}: the condition's card is open`).toBeVisible({ timeout: 2_000 })
        await expect.soft(page.locator(BAR).first(), `${at}: the card opens the bar, as before`).toHaveClass(/\bediting\b/)
        clean(at)
      })

      test(`C2 a press 4 px inside the left edge of the value opens its edit (${size.width})`, async ({ page, clean }) => {
        const at = `C2 value@${size.width} ${theme}`
        await resting(page, CONDITION)
        await press(page, await point(page, VALUE, 4))
        await expect.soft(page.locator(VALUE_EDIT), `${at}: the value is a field`).toBeFocused({ timeout: 2_000 })
        await expect.soft(page.locator(BAR).first(), `${at}: the edit opens the bar, as before`).toHaveClass(/\bediting\b/)
        clean(at)
      })
    })
  }
}

// C3 is the guard: it reads the same at the lot's base and at its tip
for (const size of [WIDE, MOUSE_PHONE]) {
  cell(size, 'light', () => {
    test(`C3 Shift selects and opens the bar (${size.width})`, async ({ page, clean }) => {
      const at = `C3 shift@${size.width}`
      await resting(page, CONDITION)
      await page.keyboard.down('Shift')
      // by the right end: the grips push the chip before the release, as before
      await press(page, await point(page, NAME, -6))
      await page.keyboard.up('Shift')
      await expect.soft(page.locator(NAME), `${at}: the condition is selected`).toHaveClass(/\bsel\b/)
      await expect.soft(page.locator(BAR).first(), `${at}: the bar is open`).toHaveClass(/\bediting\b/)
      clean(at)
    })

    test(`C3 with a value edit open, a press on another condition commits it (${size.width})`, async ({ page, clean }) => {
      const at = `C3 commit@${size.width}`
      await resting(page, `${CONDITION};${OTHER}`)
      await press(page, await point(page, VALUE, -4))
      await expect(page.locator(VALUE_EDIT)).toBeFocused()
      await page.locator(VALUE_EDIT).fill('check')
      await page.waitForTimeout(200)
      await down(page, await point(page, OTHER_NAME))
      // on the press, before any release or card
      await expect.soft(page.locator(VALUE_EDIT), `${at}: the edit is closed on the press`).toHaveCount(0, { timeout: 2_000 })
      await expect.configure({ soft: true }).poll(() => filterOf(page), { message: `${at}: the typed value is in the address`, timeout: 2_000 }).toBe(`title==check;${OTHER}`)
      await page.mouse.up()
      clean(at)
    })

    test(`C3 a field focused outside the bar loses the focus on the press (${size.width})`, async ({ page, clean }) => {
      const at = `C3 field@${size.width}`
      await resting(page, CONDITION)
      // a field of the page's own, beside the list: off the flow, so nothing moves
      await page.evaluate(() => {
        const field = document.createElement('textarea')
        field.id = 'c3-outside'
        field.style.cssText = 'position:fixed;left:0;bottom:0;width:120px;height:32px'
        document.body.append(field)
        field.focus()
      })
      await expect(page.locator('#c3-outside')).toBeFocused()
      await filterAtRest(page)
      await down(page, await point(page, NAME))
      await expect.soft(page.locator('#c3-outside'), `${at}: the field has lost the focus`).not.toBeFocused({ timeout: 2_000 })
      await page.mouse.up()
      clean(at)
    })

    test(`C3 Tab into the bar opens it (${size.width})`, async ({ page, clean }) => {
      const at = `C3 tab@${size.width}`
      await resting(page, CONDITION)
      const within = () => page.evaluate(() => !!document.activeElement?.closest('[data-testid="tor-filter"]'))
      for (let i = 0; i < 60 && !(await within()); i++) await page.keyboard.press('Tab')
      expect(await within(), `${at}: the keyboard reaches the bar`).toBe(true)
      await expect.soft(page.locator(BAR).first(), `${at}: the bar is open`).toHaveClass(/\bediting\b/)
      clean(at)
    })
  })
}

// the runs list's Sort menu stands below 1024 alone
cell(MOUSE_PHONE, 'light', () => {
  test('C3 a sort menu left open closes on the press (390)', async ({ page, clean }) => {
    await resting(page, CONDITION)
    await page.getByTestId('testrun-sort-trigger').click()
    await expect(page.locator(SORT_MENU)).toBeVisible()
    await page.waitForTimeout(400)
    await filterAtRest(page)
    await down(page, await point(page, NAME))
    await expect.soft(page.locator(SORT_MENU), 'C3 menu: closed on the press').toBeHidden({ timeout: 2_000 })
    await page.mouse.up()
    clean('C3 menu')
  })
})

cell(PHONE, 'light', () => {
  test('C3 a finger\'s tap on the name opens the card (390)', async ({ page, clean }) => {
    await resting(page, CONDITION)
    const at = await point(page, NAME, 4)
    await page.touchscreen.tap(at.x, at.y)
    await expect.soft(page.locator(POPOVER), 'C3 tap: the condition\'s card is open').toBeVisible({ timeout: 4_000 })
    clean('C3 tap')
  })
})

// ── E: the two long lists at the end of their scroll (fix-touch-rest, R7,
// A18): under FILTER_SHOTS alone. The unit cells (C8) are the gate; these
// read the same fact in a browser and leave the pair's pictures ─────────

const LONG = { testruns: 240, testcases: 300 } as const

/** the list answered on the wire with many copies of the world's first row */
async function longList(page: Page, api: keyof typeof LONG): Promise<void> {
  const first = (await (await page.request.get(`/api/v1/projects/${PROJECT}/${api}?limit=1`)).json()) as { data: Record<string, unknown>[]; page: Record<string, unknown> }
  const one = first.data[0]!
  const count = LONG[api]
  const data = Array.from({ length: count }, (_, i) => {
    const n = String(i).padStart(4, '0')
    const own = api === 'testruns' ? { externalRef: `main#${n}` } : { stableKey: `sk-${n}`, name: `case ${n}`, fullName: `com.example.Suite.case${n}` }
    return { ...one, ...own, id: `${String(one.id).slice(0, -4)}${n}` }
  })
  await page.route(new RegExp(`/api/v1/projects/${PROJECT}/${api}(\\?|$)`), (route) =>
    route.fulfill({ json: { data, links: { next: '' }, page: { ...first.page, total: count, limit: count } } }),
  )
}

/** the list's scroller taken to its end by half screens, so every row mounts:
 *  its height on opening and at the end */
async function scrollThrough(page: Page): Promise<{ opened: number; ended: number }> {
  return page.evaluate(async () => {
    let el: Element | null = document.querySelector('[data-testid="testrun-list"], [data-testid="testrun-table"], [data-testid="cases-list"]')
    while (el && !(el.scrollHeight > el.clientHeight + 1 && /auto|scroll/.test(getComputedStyle(el).overflowY))) el = el.parentElement
    const box = el ?? document.scrollingElement!
    const frames = () => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))
    const opened = box.scrollHeight
    for (let i = 0; i < 600 && box.scrollTop + box.clientHeight < box.scrollHeight - 1; i++) {
      box.scrollTop += box.clientHeight / 2
      await frames()
    }
    box.scrollTop = box.scrollHeight
    await frames()
    return { opened, ended: box.scrollHeight }
  })
}

for (const c of SHOTS
  ? ([
      { api: 'testruns', path: RUNS, widths: [390, 820] },
      { api: 'testcases', path: CASES, widths: [390, 820, 1440] },
    ] as const)
  : []) {
  for (const width of c.widths) {
    for (const theme of ['light', 'dark'] as const) {
      cell({ width, height: 1180, touch: true }, theme, () => {
        test(`E @pair ${c.api} at the end of its scroll (${width})`, async ({ page, clean }) => {
          await pinned(page)
          await longList(page, c.api)
          await settled(page, c.path)
          const height = await scrollThrough(page)
          await page.waitForTimeout(600)
          await shot(page, `e-${c.api}-end-${width}-${theme}`, { ...height, axe: await axeLines(page) })
          expect.soft(height.ended, `${c.api}@${width}: the list keeps the length it opened with`).toBe(height.opened)
          clean(`${c.api}@${width}`)
        })
      })
    }
  }
}

// ── C5, C6: the condition card follows its condition (fix-filter-card-and-chrome-rest,
// R1 to R4). The dialog holds a draft, so the card stays up while the bar is edited
// beside it: the verb must take the condition the card was opened on. The same cells
// shoot the lot's evidence pair (A18, the cheap form) ─────────────────────

const THREE = 'verdict==failed,branch==main,branch==dev'

/** the filter dialog over the runs at a filter, its card open on the n-th `branch` condition */
async function dialogCard(page: Page, filter: string, n = 0) {
  await resting(page, filter)
  await page.getByTestId('filter-expand').click()
  const dialog = page.getByTestId('filter-dialog')
  await expect(dialog).toBeVisible()
  await dialog.getByRole('button', { name: /^Edit condition branch / }).nth(n).click()
  await expect(dialog.getByTestId('filter-popover')).toBeVisible()
  await page.waitForTimeout(500)
  return dialog
}

for (const theme of ['light', 'dark'] as const) {
  for (const size of [WIDE, PHONE]) {
    cell(size, theme, () => {
      test(`C5 the first "or", then the card's verb: its own condition goes (${theme} ${size.width})`, async ({ page, clean }) => {
        const dialog = await dialogCard(page, THREE)
        await dialog.getByTestId('filter-conn-0').click()
        await page.waitForTimeout(500)
        await shot(page, `c5-after-or-${size.width}-${theme}`, { axe: await axeLines(page) })
        // a finger has the card's own verb; a mouse has the crosses, so the card's "No value" speaks for it
        if (size.touch) await dialog.getByTestId('filter-cond-remove').click()
        else await dialog.getByTestId('filter-no-value').click()
        await page.waitForTimeout(500)
        await shot(page, `c5-after-verb-${size.width}-${theme}`, { axe: await axeLines(page) })
        await dialog.getByTestId('filter-dialog-apply').click()
        await expect(dialog).toHaveCount(0)
        await expect.poll(() => filterOf(page), { message: 'C5: the other branch stands' }).toContain('branch==dev')
        expect.soft(filterOf(page), 'C5: the card\'s condition took the verb').not.toContain('branch==main')
        clean('C5')
      })
    })
  }
  cell(WIDE, theme, () => {
    test(`E the card reads its condition again, and closes without it (${theme})`, async ({ page, clean }) => {
      const dialog = await dialogCard(page, 'verdict==failed,branch=in=(main,dev)')
      await dialog.getByRole('button', { name: 'Remove value main from branch' }).click()
      await page.waitForTimeout(500)
      await shot(page, `r2-value-crossed-1440-${theme}`, { axe: await axeLines(page) })
      await expect.soft(dialog.getByTestId('filter-popover').locator('.vstep-check input:checked'), 'R2: one tick stands').toHaveCount(1)
      await dialog.getByRole('button', { name: 'Remove value dev from branch' }).click()
      await page.waitForTimeout(500)
      await shot(page, `r3-condition-removed-1440-${theme}`, { axe: await axeLines(page) })
      await expect.soft(dialog.getByTestId('filter-popover'), 'R3: no card without its condition').toHaveCount(0)
      clean('E card')
    })
  })
}

cell(WIDE, 'light', () => {
  test('C6 on a page bar the card closes when a connector changes the address', async ({ page, clean }) => {
    await resting(page, THREE)
    await page.locator(`${BAR} [aria-label="Edit condition branch ="]`).first().click()
    await expect(page.locator(POPOVER)).toBeVisible()
    await page.locator('[data-testid="filter-conn-0"]').first().click()
    await expect.poll(() => filterOf(page)).toBe('verdict==failed;branch==main,branch==dev')
    await expect(page.locator(POPOVER), 'C6: the card left with the address').toHaveCount(0)
    clean('C6')
  })
})
