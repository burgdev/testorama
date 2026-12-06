/**
 * Journeys: dashboards (openspec add-test-strategy, layer 1).
 *
 * The journey that shipped as a dead end: the dashboards list existed,
 * templates rendered, but create-from-template produced a board whose
 * KPIs read zero (wrong query wiring) — invisible to every unit test
 * because each layer was green alone. This journey walks it whole:
 * the shell's empty state → create-from-template → the board route →
 * non-zero KPIs from the SEEDED runs → the manage list cleanup.
 *
 * add-dashboard-refactoring slice B: /projects/demo/dashboards is the
 * SHELL now (the '' landing child resolves the default board; a
 * project without boards renders the template-picker empty state), and
 * delete is an INLINE confirm (never window.confirm).
 *
 * Leaves no trace: the created personal board is deleted again at the
 * end (the inline confirm), and the journey SELF-HEALS at the start —
 * a previously failed gate run accumulates copies, and the empty-state
 * landing assumes none.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

/** delete every leftover personal copy of the template board (the row
 *  menu's Delete opens the INLINE confirm — two clicks, no dialog) */
async function cleanupMine(page: Page) {
  await page.goto('/projects/demo/dashboards/manage')
  await appReady(page)
  const mine = page.locator('section[aria-label="Personal dashboards"] li.row', { hasText: 'Last test runs' })
  for (let i = 0; i < 8 && (await mine.count()) > 0; i++) {
    const before = await mine.count()
    const row = mine.first()
    await row.locator('button.iconbtn').click()
    await page.locator('.n-dropdown-option', { hasText: /^Delete$/ }).click()
    // the INLINE confirm's yes button carries its own testid (regex text
    // filters break on template whitespace; testids do not)
    await row.getByTestId(/^confirm-delete-yes-/).click()
    // wait for the deletion to land (the row count drops), never a timer
    await expect(mine).toHaveCount(before - 1)
  }
  await expect(mine).toHaveCount(0)
}

test('dashboards: create-from-template → board renders non-zero KPIs', async ({ page, clean }) => {
  // SELF-HEAL first: a failed prior run leaves copies behind, and the
  // empty-state landing (the '' child) assumes a board-less project
  await cleanupMine(page)
  clean('dashboards self-heal')

  await page.goto('/projects/demo/dashboards')
  await appReady(page)
  // empty project: the landing child stays on the template picker (the
  // empty state IS the landing — never a blank page). On the List anatomy
  // (openspec add-ui-page-anatomy task 3.C) the state is the one
  // TorEmptyState (its title is the primitive's paragraph, not a heading)
  // under the page header and its count
  await expect(page.getByTestId('dashboards-landing-header')).toBeVisible()
  await expect(page.getByTestId('dashboards-landing-empty')).toContainText('No dashboards yet')
  await expect(page.getByTestId('tor-page-header-count')).toHaveText('0 dashboards')

  // create from the KPI-carrying template (server template "last-test-runs")
  await page.getByTestId('template-last-test-runs').first().click()

  // lands directly on the created board
  await expect(page).toHaveURL(/\/projects\/demo\/dashboards\/[^/]+$/)
  await expect(page.getByTestId('dashboard-grid')).toBeVisible()
  clean('dashboards create-from-template')

  // KPI widgets render with NON-ZERO values from the seeded runs —
  // "Results" (total results) is the honest one: every seeded run has results
  const resultsKpi = page
    .locator('[data-testid^="widget-"]', { hasText: 'Results' })
    .locator('.kpi-value')
  await expect(resultsKpi.first()).toBeVisible()
  const value = await resultsKpi.first().textContent()
  expect(value?.trim(), 'KPI value renders as a number').toMatch(/^\d+(\.\d+)?%?$/)
  const num = Number.parseFloat(value ?? '0')
  expect(num, 'the Results KPI is non-zero (seeded data flows through the widget query)').toBeGreaterThan(0)
  clean('dashboard KPIs non-zero')

  // the tab strip carries the new board (auto-pinned by the create flow)
  await expect(page.getByTestId('dashboard-tabs').getByRole('tab', { name: /Last test runs/ })).toBeVisible()
  clean('dashboard tabs render')

  // leave no trace (same flow as the self-heal)
  await cleanupMine(page)
  clean('dashboard cleanup')
})

// ── fix-dashboards-tabs-a11y: the strip's ARIA structure at the journey tier
// (design 3: P4's geometry on a real layout, P5's accessible name, P6's scoped
// axe scan). The fixture is one personal board seeded from a server template
// through the API — no pin has touched it, so a fresh page falls back to the
// list order and a Duplicate through the ⋯ opens the copy as a tab AFTER it
// (same scope, same position, "(copy)" sorting last): the two-tab-or-more
// strip whose active tab is NOT the first, where the ⋯'s flex order shows.

/** the strip's scoped axe scan (P6): the wide/narrow strip row and the
 *  compact row (the classes hold at every tier), zero serious or critical */
async function scanStrip(page: Page, cell: string) {
  const results = await new AxeBuilder({ page }).include('.dtabs').include('.dchips-row').analyze()
  const serious = results.violations
    .filter((v) => v.impact === 'serious' || v.impact === 'critical')
    .map((v) => `${v.impact} ${v.id} on ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)
  expect(serious, `${cell}: the strip scans clean (serious/critical axe violations)`).toEqual([])
}

/** the demo project's boards on the journey server */
async function demoBoards(base: string): Promise<{ id: string; name: string }[]> {
  const list = (await (await fetch(`${base}/api/v1/projects/demo/dashboards`)).json()) as { data?: { id: string; name: string }[] }
  return list.data ?? []
}

/** seed one personal board from a server template through the API */
async function seedBoard(base: string, key: string): Promise<{ id: string; name: string }> {
  const templates = (await (await fetch(`${base}/api/v1/projects/demo/dashboards/templates`)).json()) as {
    data?: { key: string; name: string; doc: unknown }[]
  }
  const t = templates.data?.find((x) => x.key === key)
  expect(t, `the ${key} template is served`).toBeTruthy()
  const created = (await (
    await fetch(`${base}/api/v1/projects/demo/dashboards`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ name: t!.name, scope: 'personal', doc: t!.doc }),
    })
  ).json()) as { data?: { id: string } }
  expect(created.data?.id, 'the fixture board is created').toBeTruthy()
  return { id: created.data!.id, name: t!.name }
}

/** the fixture leaves no trace: every board named for the template goes (the
 *  self-heal at the start, the cleanup at the end; the file's own cleanup
 *  above reaches the same rows through the manage list) */
async function unseedBoards(base: string, re: RegExp) {
  for (const d of await demoBoards(base)) {
    if (re.test(d.name)) await fetch(`${base}/api/v1/projects/demo/dashboards/${d.id}`, { method: 'DELETE' })
  }
}

test('dashboards: the ⋯ sits 1 px after the ACTIVE tab, outside the tablist, on a strip whose active tab is not the first (fix-dashboards-tabs-a11y P4)', async ({ page, baseURL, clean }) => {
  const base = baseURL!
  await unseedBoards(base, /^Last test runs/)
  const first = await seedBoard(base, 'last-test-runs')
  try {
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' })
    await page.goto(`/projects/demo/dashboards/${first.id}`)
    await appReady(page)
    const strip = page.getByTestId('dashboard-tabs')
    await expect(strip).toBeVisible()
    await expect(strip.getByRole('tab', { name: new RegExp(first.name) })).toHaveAttribute('aria-selected', 'true')
    // the copy through the ⋯'s menu: Duplicate opens the copy
    await strip.locator('.dtab-menu').click()
    await page.locator('.n-dropdown-option', { hasText: /^Duplicate$/ }).click()
    await expect(page).not.toHaveURL((u) => u.pathname.endsWith(first.id))
    const copyId = page.url().split('/').pop()!
    await expect(strip.getByTestId(`tab-${copyId}`)).toHaveAttribute('aria-selected', 'true')
    // the copy is a tab AFTER its source (the strip of two or more, the active one not first)
    const tabs = strip.getByRole('tab')
    const count = await tabs.count()
    expect(count).toBeGreaterThanOrEqual(2)
    for (let i = 0; i < count - 1; i++) await expect(tabs.nth(i)).toHaveAttribute('aria-selected', 'false')
    await expect(tabs.nth(count - 1)).toHaveAttribute('aria-selected', 'true')
    clean('the copy opened as the active tab')

    // exactly one ⋯, the active tab's (the copy's)
    const menus = strip.locator('.dtab-menu')
    await expect(menus).toHaveCount(1)
    await expect(menus).toHaveAttribute('data-testid', `tab-menu-${copyId}`)
    // its geometry: 1 px right of the active tab's right edge, on its centre
    // line, inside the strip row, a 24px hit area
    const active = tabs.nth(count - 1)
    const tab = await active.boundingBox()
    const menu = await menus.boundingBox()
    const row = await strip.boundingBox()
    expect(tab && menu && row, 'the boxes are laid out').toBeTruthy()
    expect(Math.round(menu!.x - (tab!.x + tab!.width)), 'the ⋯ sits 1 px after the active tab').toBe(1)
    expect(Math.abs(menu!.y + menu!.height / 2 - (tab!.y + tab!.height / 2)), 'on the tab\u2019s centre line').toBeLessThan(1)
    expect(menu!.x).toBeGreaterThanOrEqual(row!.x)
    expect(menu!.x + menu!.width).toBeLessThanOrEqual(row!.x + row!.width)
    expect(Math.round(menu!.width)).toBe(24)
    expect(Math.round(menu!.height)).toBe(24)
    // the DOM facts: the row carries no role and holds ONE tablist; the ⋯
    // outside it, its next sibling, ordered right after its tab (the slots
    // stand at 2i: the ⋯ at 2i+1)
    expect(await strip.getAttribute('role'), 'the strip row carries no role').toBeNull()
    const facts = await strip.evaluate((el) => {
      const lists = el.querySelectorAll('[role="tablist"]')
      const tl = lists[0]
      const m = el.querySelector('.dtab-menu')
      return {
        tablists: lists.length,
        menuInTablist: !!tl && !!m && tl.contains(m),
        nextSibling: tl?.nextElementSibling === m,
        order: (m as HTMLElement | null)?.style.order ?? '',
        parent: m?.parentElement?.className ?? '',
      }
    })
    expect(facts.tablists).toBe(1)
    expect(facts.menuInTablist).toBe(false)
    expect(facts.nextSibling).toBe(true)
    expect(facts.parent).toContain('dtabs-list')
    expect(facts.order).toBe(String(2 * (count - 1) + 1))
    clean('the ⋯ after the active tab')
  } finally {
    await unseedBoards(base, /^Last test runs/)
  }
})

test('dashboards: the strip scans clean at 1440, 800 and 390; the compact More trigger\u2019s name holds its visible text (fix-dashboards-tabs-a11y P5, P6)', async ({ page, baseURL, clean }) => {
  const base = baseURL!
  await unseedBoards(base, /^Last test runs/)
  const board = await seedBoard(base, 'last-test-runs')
  const total = (await demoBoards(base)).length
  try {
    for (const [width, height, tier] of [
      [1440, 900, 'wide'],
      [800, 900, 'narrow'],
      [390, 844, 'compact'],
    ] as const) {
      await page.setViewportSize({ width, height })
      await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' })
      await page.goto(`/projects/demo/dashboards/${board.id}`)
      await appReady(page)
      const trigger = page.getByTestId('dashboard-more-trigger')
      await expect(trigger).toBeVisible()
      if (tier === 'compact') {
        // the chips yield on a board route (E2): the trigger is the switcher
        await expect(page.getByTestId('dashboard-tabs')).toHaveCount(0)
      } else {
        await expect(page.getByTestId('dashboard-tabs')).toBeVisible()
      }
      await page.evaluate(() => document.fonts.ready)
      await page.waitForTimeout(300)
      await scanStrip(page, `${tier} ${width}, fresh`)
      clean(`the strip scans clean at ${width}`)
      if (tier === 'compact') {
        // P5 at the journey tier: the ACCESSIBLE name (the role engine\u2019s)
        // holds the visible "More N", closed and open
        await expect(trigger).toHaveAccessibleName(new RegExp(`^More ${total}: open the dashboard tools \\(boards, auto-refresh, fullscreen\\)$`))
        await trigger.click()
        await expect(page.getByTestId('dashboard-more-sheet')).toBeVisible()
        await expect(trigger).toHaveAccessibleName(new RegExp(`^More ${total}: close the dashboard tools$`))
        await page.waitForTimeout(500)
        await scanStrip(page, `${tier} ${width}, the More sheet open`)
        clean('the compact trigger names its visible text')
      }
    }
  } finally {
    await unseedBoards(base, /^Last test runs/)
  }
})
