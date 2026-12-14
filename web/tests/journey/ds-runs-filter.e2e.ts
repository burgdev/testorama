/**
 * ds-runs-filter (add-ui-page-anatomy, task 1.3: D1): the Test runs
 * filter is the PAGE's own. The shell's top bar carries no filter; the
 * view mounts its one TorFilter inside a TorFilterBar as the first row
 * under the header, and the URL stays the single source of truth:
 *
 *   deeplink  a shared ?filter=<rsql> URL restores the chips in the
 *             page's bar on a cold load, and the list reads the filter
 *   edit      a chip edit writes ?filter= back through the page's bar
 *   key       `/` still focuses the filter (the shell finds it by its
 *             testid, wherever the page renders it)
 *
 * The seeded demo project carries failed and passed runs; no API
 * writes, so the journeys that mutate state never race this one.
 */
import { test, expect, appReady, samplePopoverFrames, assertPickerKeepsPageInside } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const FAILED = encodeURIComponent('verdict==failed')

/** the page's own filter: under the view's header, never in the top bar */
async function pageFilter(page: Page) {
  await appReady(page)
  const bar = page.locator('.testruns [data-testid="tor-filter"]')
  await expect(bar).toBeVisible()
  // the shell's top bar carries no filter on this route
  await expect(page.locator('.topbar [data-testid="tor-filter"]')).toHaveCount(0)
  // the bar is the first row under the header, a named search landmark
  // the header is TorPageHeader since task 2.A1 (the List master)
  const first = await page.evaluate(() => {
    const head = document.querySelector('.testruns > header.tor-page-header')
    return head?.nextElementSibling?.classList.contains('tor-filter-bar') ?? false
  })
  expect(first, 'the TorFilterBar is the first row under the header').toBe(true)
  await expect(page.locator('.testruns [role="search"][aria-label="Test runs filters"]')).toBeVisible()
  return bar
}

test('a shared ?filter= deep link restores the chips in the page bar (the top bar carries none)', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testruns?filter=${FAILED}`)
  const bar = await pageFilter(page)

  // the chips restored from the query: the field and its value
  await expect(bar.locator('.tok.field .fieldkey')).toHaveText(['verdict'])
  await expect(bar.locator('.tok.value .tok-text')).toHaveText(['failed'])
  await expect(page).toHaveURL(/filter=verdict(%3D%3D|==)failed/)

  // and the list read the same filter: the header's count line (its
  // count prop, task 2.A1) reads the matching runs
  await expect(page.getByTestId('tor-page-header-count')).toContainText('matching')
  clean('the deep link restored the chips in the page bar')
})

test('a chip edit in the page bar writes ?filter= back (the URL stays the source of truth)', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testruns?filter=${FAILED}`)
  const bar = await pageFilter(page)
  await expect(bar.locator('.tok.field .fieldkey')).toHaveText(['verdict'])

  // a condition typed beside the restored one: Enter commits the token
  // (the nav.e2e.ts precedent on the cases bar)
  await bar.getByTestId('filter-input').fill('os==linux')
  await bar.getByTestId('filter-input').press('Enter')
  await expect(page).toHaveURL(/filter=.*os(%3D%3D|==)linux/)
  await expect(bar).toContainText('linux')
  clean('the typed condition reached ?filter= through the page bar')
})

test('`/` focuses the page filter (the shell finds it by its testid, outside the top bar)', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testruns`)
  await pageFilter(page)
  await page.keyboard.press('/')
  await expect(page.locator('.testruns [data-testid="filter-input"]')).toBeFocused()
  clean('`/` focused the page filter')
})

test('the grouping picker stays inside a 390 viewport (improve-dashboards-2 R6.3; the UI review’s F-1): the panel shifts left at a right-hand trigger, every row whole — and (fix round 3, the final review’s F3) the shift binds BEFORE the card’s first paint and holds through the exit fade', async ({ page, clean }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict`)
  await appReady(page)
  // the level chip's own picker (TorGroupLevels: `group-by-0`), opened
  // at the compact tier where the panel used to span x≈100…474
  // THE FRAME SAMPLER starts BEFORE the open: the card's very first frame is
  // caught (a settled read 300ms in saw nothing of the 200ms mispaint)
  const frames = await samplePopoverFrames(page, 2500)
  await page.getByTestId('group-by-0').click()
  const panel = page.getByTestId('group-by-0-popover')
  await expect(panel).toBeVisible()
  await page.waitForTimeout(600)
  const open = (await frames()).filter((f) => !f.gone && !f.end)
  // THE FIRST FRAME WITH WIDTH carries the shift and lies inside the viewport:
  // the primitive measures in the frame the card mounts, before that frame paints
  const first = open.find((f) => (f.width ?? 0) > 0)
  expect(first, 'the card rendered').toBeTruthy()
  expect(first!.translate, `the shift binds before the first paint: the card's first frame (t=${first!.t}ms, opacity ${first!.opacity}) carries its translate`).not.toBe('')
  expect(first!.right, `the first frame lies inside the viewport (right ${first!.right})`).toBeLessThanOrEqual(390.5)
  // EVERY PAINTED FRAME lies inside, shifted: none at the un-shifted place (the 84px-past mispaint)
  const painted = open.filter((f) => (f.opacity ?? 0) > 0)
  expect(painted.length).toBeGreaterThan(0)
  for (const f of painted) {
    expect(f.right, `painted frame t=${f.t}ms (opacity ${f.opacity}): inside the viewport`).toBeLessThanOrEqual(390.5)
    expect(f.translate, `painted frame t=${f.t}ms: shifted`).not.toBe('')
  }
  console.log(`F3 runs-list open: first frame t=${first!.t} right=${first!.right} translate=${first!.translate} opacity=${first!.opacity}; ${painted.length} painted frames, the first at t=${painted[0]!.t} right=${painted[0]!.right}`)
  const card = panel.locator('xpath=ancestor::*[@role="dialog"][1]')
  const read = await card.evaluate((c) => {
    const r = (e: Element | null) => { const b = e?.getBoundingClientRect(); return b ? { left: b.left, right: b.right } : null }
    return { card: r(c), search: r(c.querySelector('.tgp-search')), nav: r(c.querySelector('.tgp-nav')) }
  })
  // THE CARD (TorPopover's `.tor-pop`, not the slot content) lies wholly inside the viewport
  // and the content sits inside the card (the fix round 2's N1: the content alone
  // shifted, the card ran 84px past the edge and the field hung out of it)
  expect(read.card!.left, 'the card starts inside the viewport').toBeGreaterThanOrEqual(-0.5)
  expect(read.card!.right, 'the card ends inside the viewport').toBeLessThanOrEqual(390.5)
  for (const k of ['search', 'nav'] as const) {
    expect(read[k]!.left, `the ${k} starts inside the card`).toBeGreaterThanOrEqual(read.card!.left - 0.5)
    expect(read[k]!.right, `the ${k} ends inside the card`).toBeLessThanOrEqual(read.card!.right + 0.5)
  }
  const rowRight = await panel.evaluate((el) => el.querySelector<HTMLElement>('.tgp-row')?.getBoundingClientRect().right ?? 0)
  expect(rowRight, 'the sampled row reads whole').toBeLessThanOrEqual(390.5)
  // THE EXIT: the picker's own Esc closes through v-model — the card fades WHERE IT
  // STANDS: every closing frame keeps the shift and lies inside (the open flip used to
  // drop the translate at the fade's start and the card jumped back past the edge)
  const exitFrames = await samplePopoverFrames(page, 900)
  await page.keyboard.press('Escape')
  await page.waitForTimeout(500)
  const closing = (await exitFrames()).filter((f) => f.closing)
  expect(closing.length, 'the exit is the real fade (closing frames sampled)').toBeGreaterThan(0)
  for (const f of closing) {
    expect(f.translate, `closing frame t=${f.t}ms (opacity ${f.opacity}): the shift kept through the fade`).not.toBe('')
    expect(f.right, `closing frame t=${f.t}ms: inside the viewport`).toBeLessThanOrEqual(390.5)
  }
  const last = closing[closing.length - 1]!
  console.log(`F3 runs-list exit: ${closing.length} closing frames, the last at t=${last.t} right=${last.right} translate=${last.translate} opacity=${last.opacity}`)
  await expect(panel).toHaveCount(0)
  clean('the grouping picker stayed inside 390 on the runs list, from its first frame to its last')
})

// ── fix-popover-wrapper-overhang, P4 + P5: the Test runs chip picker, and under a page scroll ──
test('the Test runs chip picker at 390 on a touch screen: the page stays 390 wide and the tab bar stays put (fix-popover-wrapper-overhang P4)', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'no-preference',
  })
  const page = await context.newPage()
  await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict`)
  await appReady(page)
  await assertPickerKeepsPageInside(page, 'group-by-0', 'runs chip @390')
  await context.close()
})

test('P5: with the picker open at 390 a page scroll keeps the wrapper inside and the page 390 wide (vueuc rewrites a `transform` shift at every scroll sync)', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'no-preference',
  })
  const page = await context.newPage()
  await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict`)
  await appReady(page)
  // the seed lists a few runs: the page is padded so the trigger's scroller
  // (`main.content`) scrolls under the open panel (asserted below)
  await page.evaluate(() => {
    const spacer = document.createElement('div')
    spacer.style.cssText = 'height: 2000px'
    document.querySelector('.testruns')!.appendChild(spacer)
  })
  await page.getByTestId('group-by-0').click()
  await expect(page.locator('.tor-pop').first()).toBeVisible()
  await page.waitForTimeout(500)
  const read = () => page.evaluate(() => {
    const w = document.querySelector('.tor-pop')!.closest('.v-binder-follower-content')!.getBoundingClientRect()
    return { left: w.left, right: w.right, top: w.top, docWidth: document.documentElement.scrollWidth }
  })
  // the trigger's scroller: the nearest ancestor that scrolls (or the page)
  const scroller = await page.evaluate(() => {
    let el: HTMLElement | null = document.querySelector<HTMLElement>('[data-testid="group-by-0"]')
    while (el && !(el.scrollHeight > el.clientHeight + 20 && /(auto|scroll)/.test(getComputedStyle(el).overflowY))) el = el.parentElement
    const t = (el ?? document.scrollingElement) as HTMLElement
    return { scrollable: t.scrollHeight > t.clientHeight + 20, page: !el }
  })
  expect(scroller.scrollable, 'the trigger\'s scroller can scroll (the seed has enough runs)').toBe(true)
  const before = await read()
  expect(before.docWidth).toBeLessThanOrEqual(390)
  const moved = await page.evaluate(() => {
    let el: HTMLElement | null = document.querySelector<HTMLElement>('[data-testid="group-by-0"]')
    while (el && !(el.scrollHeight > el.clientHeight + 20 && /(auto|scroll)/.test(getComputedStyle(el).overflowY))) el = el.parentElement
    const t = (el ?? document.scrollingElement) as HTMLElement
    const from = t.scrollTop
    t.scrollTop = from + 60
    return t.scrollTop - from
  })
  expect(moved, 'the trigger\'s scroller moved').toBeGreaterThan(0)
  await page.waitForTimeout(400)
  const after = await read()
  expect(after.left, 'the wrapper stays inside at its left').toBeGreaterThanOrEqual(-0.5)
  expect(after.right, `the wrapper stays inside at its right (${after.right})`).toBeLessThanOrEqual(390.5)
  expect(after.docWidth, 'the page stays 390 wide').toBeLessThanOrEqual(390)
  await context.close()
})
