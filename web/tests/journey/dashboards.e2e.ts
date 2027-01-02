/**
 * Journeys: dashboards (openspec add-test-strategy, layer 1).
 *
 * fix-false-facts R12: `demo` has test runs, so with no board its section
 * opens on the read-only default board, and "Save as my dashboard" is the
 * create-from-template verb the first cell walks. The default board's own
 * cells (and their evidence shots) stand at the end of this file.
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
import { createHash } from 'node:crypto'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { test, expect, appReady, samplePopoverFrames, assertPickerKeepsPageInside } from './helpers'
import { DAY, pose, shot, mkRun, noSidewaysScroll, axeClean } from './falseFactsWorld'
import type { Pose } from './falseFactsWorld'
import type { APIRequestContext, Page } from '@playwright/test'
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
  // landing (the '' child) assumes a board-less project
  await cleanupMine(page)
  clean('dashboards self-heal')

  await page.goto('/projects/demo/dashboards')
  await appReady(page)
  // a project with test runs and no board: the read-only default board
  // (fix-false-facts R12), never "No dashboards yet"
  await expect(page.getByTestId('dashboards-default')).toBeVisible()
  await expect(page.getByTestId('dashboards-landing-header')).toContainText('default view, not saved')
  await expect(page.getByText('No dashboards yet')).toHaveCount(0)

  // create from the KPI-carrying template (server template "last-test-runs")
  await page.getByTestId('default-board-save').click()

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
      // R2.3 (DSH-2, RULED yes): at compact ON A BOARD the chip strip
      // renders — the ACTIVE board's chip leads — beside the trigger
      const tabs = page.locator('[role="tab"]')
      if (tier === 'compact') {
        await expect(page.getByTestId('dashboard-tabs')).toBeVisible()
        await expect(tabs.first()).toHaveAttribute('aria-selected', 'true')
      } else {
        await expect(page.getByTestId('dashboard-tabs')).toBeVisible()
      }
      await page.evaluate(() => document.fonts.ready)
      await page.waitForTimeout(300)
      await scanStrip(page, `${tier} ${width}, fresh`)
      clean(`the strip scans clean at ${width}`)
      if (tier === 'compact') {
        // P5 at the journey tier (R2.1): the ACCESSIBLE name (the role
        // engine's) holds the visible "More N" — N the HIDDEN chips, no
        // count when none — closed and open
        const shown = await tabs.count()
        const hidden = total - shown
        const openName = hidden > 0
          ? `More ${hidden}: open the dashboard tools (boards, auto-refresh, fullscreen)`
          : 'More: open the dashboard tools (boards, auto-refresh, fullscreen)'
        const closeName = hidden > 0 ? `More ${hidden}: close the dashboard tools` : 'More: close the dashboard tools'
        await expect(trigger).toHaveAccessibleName(openName)
        await trigger.click()
        await expect(page.getByTestId('dashboard-more-sheet')).toBeVisible()
        await expect(trigger).toHaveAccessibleName(closeName)
        await page.waitForTimeout(500)
        await scanStrip(page, `${tier} ${width}, the More sheet open`)
        clean('the compact trigger names its visible text')
      }
    }
  } finally {
    await unseedBoards(base, /^Last test runs/)
  }
})

// ── fix round 3, the final code review's F1: the strip's ALWAYS-KEPT ACTIVE TAB IS BUDGETED.
// Six boards, short names and long; the active board the LAST in strip order (the likeliest to
// sit behind More) and the one before it; at 1024, 1150 and 1280 (the wide tier's floor to its
// middle) the active tab and its ⋯ lie whole inside the scroller and the More trigger's count is
// the hidden count. Before the fix the prefix filled the scroller to its edge (I2's single
// reserve) and the appended active tab hung past its overflow: 11 of these 24 cells, the trigger
// reading "More" with no count while the active tab was a sliver.
const F1_SHORT = ['Quality', 'Flaky tests', 'Last test runs', 'Nightly', 'Releases', 'Mobile']
const F1_LONG = ['Acceptance Flow Board One', 'Acceptance Flow Board Two', 'Acceptance Flow Board Three', 'Acceptance Flow Board Four', 'Acceptance Flow Board Five', 'Acceptance Flow Board Six']
const F1_LEFTOVER = /^(Quality|Flaky tests|Last test runs|Nightly|Releases|Mobile|Acceptance Flow Board (One|Two|Three|Four|Five|Six))$/

test('fix round 3 (the final code review’s F1): the ACTIVE tab behind More is BUDGETED — at 1024, 1150 and 1280, short and long names, its tab and its ⋯ lie whole inside the scroller and the More count is the hidden count', async ({ page, baseURL, clean }) => {
  const base = baseURL!
  // the self-heal: a red prior run leaves its six-board fixtures behind
  await unseedBoards(base, F1_LEFTOVER)
  const templates = (await (await fetch(`${base}/api/v1/projects/demo/dashboards/templates`)).json()) as { data?: { doc: unknown }[] }
  const doc = templates.data?.[0]?.doc
  expect(doc, 'a template is served').toBeTruthy()
  /** the strip's read: the scroller's own overflow, the active tab's and its ⋯'s boxes against the scroller's, the trigger's text */
  const read = () => page.evaluate(() => {
    const s = document.querySelector<HTMLElement>('.dtabs-list')!
    const sr = s.getBoundingClientRect()
    const tabs = [...document.querySelectorAll<HTMLElement>('.dtabs [role="tab"]')]
    const act = tabs.find((t) => t.getAttribute('aria-selected') === 'true')
    const menu = document.querySelector<HTMLElement>('.dtabs-list .dtab-menu')
    const ar = act?.getBoundingClientRect()
    const mr = menu?.getBoundingClientRect()
    const inside = (r: DOMRect | undefined) => !!r && r.left >= sr.left - 0.5 && r.right <= sr.right + 0.5
    return {
      shown: tabs.length,
      clip: s.scrollWidth - s.clientWidth,
      active: act ? { name: act.querySelector('.tname')?.textContent ?? '', right: Math.round(ar!.right), whole: inside(ar) } : null,
      menu: menu && mr ? { right: Math.round(mr.right), whole: inside(mr) } : null,
      scrollerRight: Math.round(sr.right),
      more: document.querySelector('.dtabs .more-trigger')?.textContent?.trim().replace(/\s+/g, ' ') ?? null,
    }
  })
  const ids: string[] = []
  try {
    for (const names of [F1_SHORT, F1_LONG]) {
      // ONE set at a time: the set's six boards alone stand in the strip (the
      // previous set is deleted before the next is created)
      const setIds: string[] = []
      for (const name of names) {
        const res = await page.request.post('/api/v1/projects/demo/dashboards', { data: { name, doc } })
        const created = ((await res.json()) as { data?: { id?: string } }).data
        expect(created?.id, name).toBeTruthy()
        ids.push(created!.id!)
        setIds.push(created!.id!)
      }
      const list = (await (await page.request.get('/api/v1/projects/demo/dashboards')).json()) as { data?: { id: string; name: string; position: number }[] }
      const sorted = [...(list.data ?? [])].filter((d) => setIds.includes(d.id)).sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
      expect(sorted).toHaveLength(6)
      for (const width of [1024, 1150, 1280]) {
        await page.setViewportSize({ width, height: 800 })
        for (const idx of [5, 4]) {
          await page.goto(`/projects/demo/dashboards/${sorted[idx]!.id}`)
          await expect(page.getByTestId('dashboard-tabs')).toBeVisible()
          await page.waitForTimeout(600) // the strip's ResizeObserver measures
          const r = await read()
          const cell = `${names === F1_SHORT ? 'short' : 'long'} @${width} active=#${idx + 1} (${sorted[idx]!.name})`
          // 1. THE ACTIVE TAB IS WHOLE inside the scroller, named for the board
          expect(r.active, `${cell}: the active tab renders`).not.toBeNull()
          expect(r.active!.name, `${cell}: the active tab is the board's`).toBe(sorted[idx]!.name)
          expect(r.active!.whole, `${cell}: the active tab lies whole inside the scroller (right ${r.active!.right} vs the scroller's ${r.scrollerRight})`).toBe(true)
          // 2. ITS ⋯ IS WHOLE too (outside zen it renders right after the tab)
          expect(r.menu, `${cell}: the active tab's ⋯ renders`).not.toBeNull()
          expect(r.menu!.whole, `${cell}: the ⋯ lies whole inside the scroller (right ${r.menu!.right} vs ${r.scrollerRight})`).toBe(true)
          // 3. NOTHING in the scroller hangs past its overflow
          expect(r.clip, `${cell}: the scroller clips nothing (scrollWidth - clientWidth)`).toBeLessThanOrEqual(1)
          // 4. THE COUNT IS THE HIDDEN COUNT: the boards not rendered in the strip, "More" alone when none
          const hidden = 6 - r.shown
          expect(r.more, `${cell}: the trigger's count`).toBe(hidden > 0 ? `More ${hidden}` : 'More')
          console.log(`F1 cell ${cell}: shown ${r.shown}, clip ${r.clip}, active right ${r.active!.right}, ⋯ right ${r.menu!.right}, scroller right ${r.scrollerRight}, trigger "${r.more}"`)
        }
      }
      // the set leaves before the next one stands in the strip
      for (const id of setIds) await page.request.delete(`/api/v1/projects/demo/dashboards/${id}`)
    }
    // IN-APP: from a board inside the prefix at 1024 (short names) the viewer picks the FIRST
    // board behind More from the popover — the route changes without a load, and the strip
    // re-measures for the new active tab (its width unknown until it renders)
    const shortIds: string[] = []
    for (const name of F1_SHORT) {
      const res = await page.request.post('/api/v1/projects/demo/dashboards', { data: { name, doc } })
      const created = ((await res.json()) as { data?: { id?: string } }).data
      expect(created?.id, name).toBeTruthy()
      ids.push(created!.id!)
      shortIds.push(created!.id!)
    }
    await page.setViewportSize({ width: 1024, height: 800 })
    const list = (await (await page.request.get('/api/v1/projects/demo/dashboards')).json()) as { data?: { id: string; name: string; position: number }[] }
    const sorted = [...(list.data ?? [])].filter((d) => shortIds.includes(d.id)).sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
    expect(sorted).toHaveLength(6)
    await page.goto(`/projects/demo/dashboards/${sorted[0]!.id}`)
    await expect(page.getByTestId('dashboard-tabs')).toBeVisible()
    await page.waitForTimeout(600)
    const before = await read()
    const firstHidden = sorted[before.shown]
    expect(firstHidden, `at 1024 a board hides behind More (shown ${before.shown})`).toBeTruthy()
    await page.getByTestId('dashboard-more-trigger').click()
    const row = page.locator('.tor-pop .more-open', { hasText: firstHidden!.name }).first()
    await expect(row).toBeVisible()
    await row.click()
    await expect(page).toHaveURL(new RegExp(`/dashboards/${firstHidden!.id}`))
    await page.waitForTimeout(600) // the active change re-measures through the MAX reset
    const after = await read()
    expect(after.active!.name, 'in-app: the picked board is the active tab').toBe(firstHidden!.name)
    expect(after.active!.whole, `in-app @1024: the active tab lies whole inside the scroller (right ${after.active!.right} vs ${after.scrollerRight})`).toBe(true)
    expect(after.menu!.whole, 'in-app @1024: its ⋯ lies whole inside the scroller').toBe(true)
    expect(after.clip, 'in-app @1024: the scroller clips nothing').toBeLessThanOrEqual(1)
    expect(after.more, 'in-app @1024: the count is the hidden count').toBe(`More ${6 - after.shown}`)
    console.log(`F1 cell in-app short @1024: shown ${after.shown}, clip ${after.clip}, active right ${after.active!.right}, ⋯ right ${after.menu!.right}, scroller right ${after.scrollerRight}, trigger "${after.more}"`)
    clean('F1 the budgeted active tab')
  } finally {
    // the fixture leaves no trace, a red pin included
    for (const id of ids) await page.request.delete(`/api/v1/projects/demo/dashboards/${id}`)
    await unseedBoards(base, F1_LEFTOVER)
  }
})

test('F-OP-3 (the opus UI review; pre-existing at the merge-base): at the narrow tier a DIRECT LOAD on the last of six long-named boards scrolls the active tab into view — at 900, 820 and 700 the tab\u2019s box lies inside the scroller\u2019s', async ({ page, baseURL, clean }) => {
  const base = baseURL!
  await unseedBoards(base, F1_LEFTOVER)
  const templates = (await (await fetch(`${base}/api/v1/projects/demo/dashboards/templates`)).json()) as { data?: { doc: unknown }[] }
  const doc = templates.data?.[0]?.doc
  expect(doc, 'a template is served').toBeTruthy()
  const ids: string[] = []
  try {
    for (const name of F1_LONG) {
      const res = await page.request.post('/api/v1/projects/demo/dashboards', { data: { name, doc } })
      const created = ((await res.json()) as { data?: { id?: string } }).data
      expect(created?.id, name).toBeTruthy()
      ids.push(created!.id!)
    }
    const list = (await (await page.request.get('/api/v1/projects/demo/dashboards')).json()) as { data?: { id: string; name: string; position: number }[] }
    const sorted = [...(list.data ?? [])].filter((d) => ids.includes(d.id)).sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
    expect(sorted).toHaveLength(6)
    for (const width of [900, 820, 700]) {
      await page.setViewportSize({ width, height: 800 })
      await page.goto(`/projects/demo/dashboards/${sorted[5]!.id}`)
      await expect(page.getByTestId('dashboard-tabs')).toBeVisible()
      await page.waitForTimeout(800)
      const r = await page.evaluate(() => {
        const s = document.querySelector<HTMLElement>('.dtabs-list')!
        const sr = s.getBoundingClientRect()
        const act = [...document.querySelectorAll<HTMLElement>('.dtabs [role="tab"]')].find((t) => t.getAttribute('aria-selected') === 'true')!.getBoundingClientRect()
        return { overflows: s.scrollWidth > s.clientWidth, scrollLeft: Math.round(s.scrollLeft), left: Math.round(act.left), right: Math.round(act.right), sl: Math.round(sr.left), sr: Math.round(sr.right) }
      })
      expect(r.overflows, `@${width}: the fixture overflows the narrow strip`).toBe(true)
      expect(r.left >= r.sl - 1 && r.right <= r.sr + 1, `@${width}: the active tab (${r.left}..${r.right}) lies inside the scroller (${r.sl}..${r.sr}), scrollLeft ${r.scrollLeft}`).toBe(true)
    }
    clean('F-OP-3 the direct-load narrow strip')
  } finally {
    for (const id of ids) await page.request.delete(`/api/v1/projects/demo/dashboards/${id}`)
    await unseedBoards(base, F1_LEFTOVER)
  }
})

test('the grouping picker stays inside a 390 viewport on the board bar (improve-dashboards-2 R6.3; the UI review’s F-1) — and (fix round 3, the final review’s F3) the shift binds BEFORE the card’s first paint and holds through the exit fade', async ({ page, baseURL, clean }) => {
  const base = baseURL!
  // a scratch board from the template (the journey seed ships no
  // project board; the file's own self-heal reaches the same rows)
  await unseedBoards(base, /^Last test runs/)
  const board = await seedBoard(base, 'last-test-runs')
  try {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto(`/projects/demo/dashboards/${board.id}?group_by=verdict`)
    await appReady(page)
    // the board's filter bar namespaces its TorGroupLevels `board-`:
    // the trigger is board-group-by-0, its panel board-group-by-0-popover.
    // THE FRAME SAMPLER starts BEFORE the open (the runs-list twin's shape)
    const frames = await samplePopoverFrames(page, 2500)
    await page.getByTestId('board-group-by-0').click()
    const panel = page.getByTestId('board-group-by-0-popover')
    await expect(panel).toBeVisible()
    await page.waitForTimeout(600)
    const open = (await frames()).filter((f) => !f.gone && !f.end)
    const first = open.find((f) => (f.width ?? 0) > 0)
    expect(first, 'the card rendered').toBeTruthy()
    expect(first!.translate, `the shift binds before the first paint: the card's first frame (t=${first!.t}ms, opacity ${first!.opacity}) carries its translate`).not.toBe('')
    expect(first!.right, `the first frame lies inside the viewport (right ${first!.right})`).toBeLessThanOrEqual(390.5)
    const painted = open.filter((f) => (f.opacity ?? 0) > 0)
    expect(painted.length).toBeGreaterThan(0)
    for (const f of painted) {
      expect(f.right, `painted frame t=${f.t}ms (opacity ${f.opacity}): inside the viewport`).toBeLessThanOrEqual(390.5)
      expect(f.translate, `painted frame t=${f.t}ms: shifted`).not.toBe('')
    }
    console.log(`F3 board-bar open: first frame t=${first!.t} right=${first!.right} translate=${first!.translate} opacity=${first!.opacity}; ${painted.length} painted frames, the first at t=${painted[0]!.t} right=${painted[0]!.right}`)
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
    // THE EXIT through the picker's own Esc: the card fades where it stands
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
    console.log(`F3 board-bar exit: ${closing.length} closing frames, the last at t=${last.t} right=${last.right} translate=${last.translate} opacity=${last.opacity}`)
    await expect(panel).toHaveCount(0)
    clean('the grouping picker stayed inside 390 on the board bar, from its first frame to its last')
  } finally {
    await unseedBoards(base, /^Last test runs/)
  }
})

test('F-3: at 390 on a touch screen the widget header\u2019s form switch and menu stand 44 WIDE as well as 44 tall (the standing floor; the UI review\u2019s F-3)', async ({ browser, baseURL, clean }) => {
  const base = baseURL!
  await unseedBoards(base, /^Last test runs/)
  const board = await seedBoard(base, 'last-test-runs')
  // a coarse pointer (hasTouch + isMobile, the ds-runs-floors recipe)
  const context = await browser.newContext({
    baseURL: base,
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  try {
    await page.goto(`/projects/demo/dashboards/${board.id}`)
    await appReady(page)
    // the verdict trend's header carries both controls (the form trigger
    // at rest since Q3; the \u22ef menu always visible below 1024)
    await expect(page.locator('.widget .wform').first()).toBeVisible()
    await expect(page.locator('.widget .wmenu').first()).toBeVisible()
    // THE MEASURE, never a style read: from each control's centre,
    // elementFromPoint walks 1px each way while the point stays inside
    // the control (its box or its .tor-hit pseudo)
    const hitBox = (sel: string) => page.evaluate((s) => {
      const el = document.querySelector<HTMLElement>(s)
      if (!el) return { w: -1, h: -1 }
      el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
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
      if (!inside(cx, cy)) return { w: 0, h: 0 }
      return { w: walk(-1, 0) + walk(1, 0) + 1, h: walk(0, -1) + walk(0, 1) + 1 }
    }, sel)
    const form = await hitBox('.widget .wform')
    const menu = await hitBox('.widget .wmenu')
    // THE FLOOR IS 44 BY 44 (fix round 2's I3: the walk read 32 tall
    // while the title row's top padding and the body ate the inset): the
    // edge taps take the claimed extent directly, 21px either side of
    // the centre on BOTH axes, and the walk agrees.
    expect(form.w, 'the form switch stands 44 wide').toBeGreaterThanOrEqual(44)
    expect(menu.w, 'the widget menu stands 44 wide').toBeGreaterThanOrEqual(44)
    expect(form.h, 'the form switch stands 44 tall').toBeGreaterThanOrEqual(44)
    expect(menu.h, 'the widget menu stands 44 tall').toBeGreaterThanOrEqual(44)
    const edgeTaps = (sel: string) => page.evaluate((s) => {
      const el = document.querySelector<HTMLElement>(s)
      if (!el) return { left: false, right: false, up: false, down: false }
      const r = el.getBoundingClientRect()
      const cx = Math.round(r.left + r.width / 2)
      const cy = Math.round(r.top + r.height / 2)
      const inside = (x: number, y: number) => {
        const hit = document.elementFromPoint(x, y)
        return !!hit && (hit === el || el.contains(hit))
      }
      return { left: inside(cx - 21, cy), right: inside(cx + 21, cy), up: inside(cx, cy - 21), down: inside(cx, cy + 21) }
    }, sel)
    const formTaps = await edgeTaps('.widget .wform')
    const menuTaps = await edgeTaps('.widget .wmenu')
    expect(formTaps.left && formTaps.right, 'the form switch\u2019s 44-wide edges tap true').toBe(true)
    expect(menuTaps.left && menuTaps.right, 'the widget menu\u2019s 44-wide edges tap true').toBe(true)
    expect(formTaps.up && formTaps.down, 'the form switch\u2019s 44-tall edges tap true').toBe(true)
    expect(menuTaps.up && menuTaps.down, 'the widget menu\u2019s 44-tall edges tap true').toBe(true)
    clean('F-3 hit floors measured')
  } finally {
    await context.close()
    await unseedBoards(base, /^Last test runs/)
  }
})

test('F-4 (the final code review’s F4): at 390 on a touch screen a TOOL-LESS widget header keeps its landed 8px — the TV board’s titles and the solo widget page’s marks sit where a fine pointer puts them', async ({ browser, baseURL }) => {
  const base = baseURL!
  await unseedBoards(base, /^Last test runs/)
  const board = await seedBoard(base, 'last-test-runs')
  // a coarse pointer (hasTouch + isMobile, the F-3 journey's recipe): the
  // I3 rule's media query matches, so the scope is what this pin reads
  const context = await browser.newContext({
    baseURL: base,
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  // this page is the context's own, not the clean fixture's: its guard is local
  const failures: string[] = []
  page.on('response', (r) => {
    if (r.status() >= 400 && !/\/api\/v1\/auth\/sessions$/.test(r.url())) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
  })
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
  type HeaderRead = { tools: boolean; padTop: number | null; textTop: number | null }
  /** a header that rendered (both reads present) */
  const laid = (r: HeaderRead): r is HeaderRead & { padTop: number; textTop: number } => r.padTop !== null && r.textTop !== null
  /** every tile's header: does it carry the tools row, its computed top padding, the first text's top off the card's top edge */
  const headers = (): Promise<HeaderRead[]> => page.evaluate(() => [...document.querySelectorAll<HTMLElement>('.widget')].map((w) => {
    const card = w.getBoundingClientRect()
    const h = w.querySelector<HTMLElement>('.wtitle')
    const first = h?.querySelector('.wtitle-text, .wmark')
    return {
      tools: !!w.querySelector('.wtools'),
      padTop: h ? Number.parseFloat(getComputedStyle(h).paddingTop) : null,
      textTop: first ? first.getBoundingClientRect().top - card.top : null,
    }
  }))
  try {
    // THE TV BOARD: no interactive chrome, so no tools row on any tile (R1.2)
    await page.goto(`/projects/demo/dashboards/${board.id}?zen=1&tv=1&group_by=verdict`)
    await page.locator('.widget').first().waitFor({ state: 'visible', timeout: 15000 })
    await page.waitForTimeout(500)
    const tv = (await headers()).filter(laid)
    expect(tv.length, 'the TV board renders titled headers').toBeGreaterThan(0)
    expect(tv.every((r) => !r.tools), 'the TV board carries no tools row').toBe(true)
    for (const [i, r] of tv.entries()) {
      expect(r.padTop, `TV tile ${i}: the tool-less header keeps its 8px top padding`).toBe(8)
      expect(r.textTop, `TV tile ${i}: the title sits at its landed offset, never 1px from the card's top edge`).toBeGreaterThanOrEqual(8)
    }
    // THE SOLO WIDGET PAGE: the marks' header (the page's bar names the
    // widget, R7.2), no tools on the single-widget surface
    const doc = ((await (await fetch(`${base}/api/v1/projects/demo/dashboards/${board.id}`)).json()) as { data?: { doc?: { widgets?: { id: string }[] } } }).data?.doc
    const wids = (doc?.widgets ?? []).map((w) => w.id)
    expect(wids.length, 'the board document lists its widgets').toBeGreaterThan(0)
    let solo: (HeaderRead & { padTop: number; textTop: number }) | null = null
    for (const wid of wids.slice(0, 8)) {
      await page.goto(`/projects/demo/dashboards/${board.id}/widgets/${wid}?group_by=verdict`)
      await page.locator('.widget').first().waitFor({ state: 'visible', timeout: 15000 })
      await page.waitForTimeout(400)
      const rows = (await headers()).filter(laid)
      if (rows.length) { solo = rows[0]!; break }
    }
    expect(solo, 'a solo widget page renders its marks header').not.toBeNull()
    expect(solo!.tools, 'the solo surface carries no tools row').toBe(false)
    expect(solo!.padTop, 'the solo page’s tool-less header keeps its 8px top padding').toBe(8)
    expect(solo!.textTop, 'the solo page’s marks sit at their landed offset').toBeGreaterThanOrEqual(8)
    expect(failures, 'F-4: zero failed fetches on the TV board and the solo page').toEqual([])
  } finally {
    await context.close()
    await unseedBoards(base, /^Last test runs/)
  }
})

// ── the 44px floor on the Group by control (openspec fix-grouping-control-and-defect-head,
// F1; design 8's P5, the dashboards' two hosts): the board's filter bar and the builder's
// settings row take the floor from the primitive with no edit of their own. Before the
// fix-forward their add stood 24 tall (the shared .tor-hit band, as wide as its control,
// was all a finger found). These legs append after improve-dashboards-2's (the landing
// order: this change lands after it) ──

/** the effective hit box of `sel`'s first match (the floors journeys' own
 *  probe): from its centre, walk each way while elementFromPoint stays
 *  inside the control; a fractional edge costs no pixel (the floored AND
 *  the ceiled centre, the wider reach kept) */
async function groupHitBox(page: Page, sel: string): Promise<{ w: number; h: number; sel: string }> {
  return page.evaluate((s) => {
    const el = document.querySelector<HTMLElement>(s)
    if (!el) return { w: -1, h: -1, sel: s }
    el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    const r = el.getBoundingClientRect()
    const cxs = [Math.floor(r.left + r.width / 2), Math.ceil(r.left + r.width / 2)]
    const cys = [Math.floor(r.top + r.height / 2), Math.ceil(r.top + r.height / 2)]
    const inside = (x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    const walk = (dx: number, dy: number, cx: number, cy: number) => {
      let n = 0
      while (n < 80 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
      return n
    }
    let w = 0
    let h = 0
    for (const cx of cxs) {
      for (const cy of cys) {
        if (!inside(cx, cy)) continue
        w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
        h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
      }
    }
    return { w, h, sel: s }
  }, sel)
}

/** the two laws of one control under a coarse pointer: every trigger box
 *  measures at least 44 by 44, the chip's own box at least 44 tall */
async function expectGroupingFloor(page: Page, testid: string, where: string, flat: boolean) {
  const boxes: { w: number; h: number; sel: string }[] = []
  if (flat) {
    boxes.push(await groupHitBox(page, `[data-testid="${testid}-add"]`))
  } else {
    boxes.push(await groupHitBox(page, `[data-testid="${testid}-0"]`))
    boxes.push(await groupHitBox(page, `[data-testid="${testid}-remove-0"]`))
    const chip = await page.getByTestId(`${testid}-chip-0`).evaluate((el) => el.getBoundingClientRect().height)
    expect(chip, `${where}: the chip's box stands 44 tall (measured ${chip})`).toBeGreaterThanOrEqual(44)
  }
  const small = boxes.filter((b) => b.w < 44 || b.h < 44).map((b) => `${b.sel}: ${b.w}x${b.h}`)
  expect(small, `${where}: grouping controls under 44 by 44`).toEqual([])
}

test('F1 (fix-grouping-control-and-defect-head): at 390 on a touch screen the board\\u2019s Group by add stands 44 by 44 from flat, and under one level its pick and remove do with the chip 44 tall', async ({ browser, baseURL, clean }) => {
  const base = baseURL!
  await unseedBoards(base, /^Last test runs/)
  const board = await seedBoard(base, 'last-test-runs')
  const context = await browser.newContext({
    baseURL: base,
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  try {
    // FLAT: the board's filter bar names its control `board-group-by`
    await page.goto(`/projects/demo/dashboards/${board.id}`)
    await appReady(page)
    await expect(page.getByTestId('board-group-by')).toBeVisible()
    await expectGroupingFloor(page, 'board-group-by', 'the board bar at 390, from flat', true)
    // UNDER ONE LEVEL: the viewer's grouping (the URL)
    await page.goto(`/projects/demo/dashboards/${board.id}?group_by=verdict`)
    await appReady(page)
    await expect(page.getByTestId('board-group-by-0')).toBeVisible()
    await expectGroupingFloor(page, 'board-group-by', 'the board bar at 390, under one level', false)
    clean('the board bar\\u2019s grouping control measures the floor')
  } finally {
    await context.close()
    await unseedBoards(base, /^Last test runs/)
  }
})

test('F1 (fix-grouping-control-and-defect-head): the builder\\u2019s settings row takes the same floor at a coarse pointer: the add 44 by 44 from flat, the pick and the remove under its default grouping', async ({ browser, baseURL, clean }) => {
  const base = baseURL!
  await unseedBoards(base, /^Last test runs/)
  const board = await seedBoard(base, 'last-test-runs')
  // a COARSE pointer above the compact tier (820 touch): the builder does
  // not exist at 640 or less (DashboardBoardView's /edit entry gate lands
  // a phone on the view), so the settings row's floor is measured where
  // the builder renders and the pointer is still coarse
  const context = await browser.newContext({
    baseURL: base,
    viewport: { width: 820, height: 1100 },
    hasTouch: true,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  try {
    expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the pointer is coarse at this tier').toBe(true)
    await page.goto(`/projects/demo/dashboards/${board.id}/edit`)
    await appReady(page)
    await expect(page.getByTestId('settings-grouping')).toBeVisible()
    // FLAT: the draft's default grouping is none; the add trigger's box
    await expectGroupingFloor(page, 'settings-group-levels', 'the builder\\u2019s settings row at 820 coarse, from flat', true)
    // THE ADD: the picker's verdict row sets the draft's default (its
    // click is the DOM's own: the row sits in the panel's sticky column)
    await page.getByTestId('settings-group-levels-add').click()
    await expect(page.getByTestId('settings-group-levels-add-field-verdict')).toBeAttached()
    await page.evaluate(() => document.querySelector<HTMLElement>('[data-testid="settings-group-levels-add-field-verdict"]')!.click())
    await expect(page.getByTestId('settings-group-levels-0')).toBeVisible()
    await page.waitForTimeout(200) // the picker's exit fade
    await expectGroupingFloor(page, 'settings-group-levels', 'the builder\\u2019s settings row at 820 coarse, under one level', false)
    clean('the builder\\u2019s settings row measures the floor')
  } finally {
    await context.close()
    await unseedBoards(base, /^Last test runs/)
  }
})

// ── fix-popover-wrapper-overhang, P4: the wrapper shifts, the page stays inside ──
for (const [w, h] of [[390, 844], [360, 800]] as const) {
  test(`the board bar's chip picker at ${w} on a touch screen: the page stays ${w} wide and the tab bar stays put (fix-popover-wrapper-overhang P4)`, async ({ browser, baseURL }) => {
    const base = baseURL!
    await unseedBoards(base, /^Last test runs/)
    const board = await seedBoard(base, 'last-test-runs')
    const context = await browser.newContext({
      baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
      viewport: { width: w, height: h },
      hasTouch: true,
      isMobile: true,
      reducedMotion: 'no-preference',
    })
    const page = await context.newPage()
    try {
      await page.goto(`/projects/demo/dashboards/${board.id}?group_by=verdict`)
      await appReady(page)
      await assertPickerKeepsPageInside(page, 'board-group-by-0', `board bar @${w}`)
    } finally {
      await context.close()
      await unseedBoards(base, /^Last test runs/)
    }
  })
}

// ── fix-false-facts R12: runs and no board. The landing is the shipped "Last
// test runs" template from the project's own data, read-only, and saving it
// is the one primary. A project of each cell's own, so no other journey's
// board reaches it (design, section 4: the FULL evidence, markup moves).

const DEFAULT_POSES: Pose[] = [
  { tag: '1440-light', size: { width: 1440, height: 900 }, scheme: 'light' },
  { tag: '1440-dark', size: { width: 1440, height: 900 }, scheme: 'dark' },
  { tag: '820-light', size: { width: 820, height: 1180 }, scheme: 'light' },
  { tag: '820-dark', size: { width: 820, height: 1180 }, scheme: 'dark' },
  { tag: '390-light', size: { width: 390, height: 844 }, scheme: 'light' },
  { tag: '390-dark', size: { width: 390, height: 844 }, scheme: 'dark' },
]

async function boardsOf(request: APIRequestContext, project: string): Promise<{ id: string; name: string }[]> {
  const res = await request.get(`/api/v1/projects/${project}/dashboards`)
  return ((await res.json()) as { data?: { id: string; name: string }[] }).data ?? []
}

/** a project with test runs; the boards an earlier run saved are removed */
async function boardless(request: APIRequestContext, project: string): Promise<void> {
  for (const [ref, age, failed] of [['ff-default#1', 2, true], ['ff-default#2', 1, false]] as const) {
    const start = Date.now() - age * DAY
    await mkRun(request, project, ref, {
      results: [
        { name: 'checkout', status: 'passed', start },
        { name: 'payment', status: failed ? 'failed' : 'passed', start: start + 1000 },
      ],
      finish: true,
    })
  }
  for (const b of await boardsOf(request, project)) {
    const gone = await request.delete(`/api/v1/projects/${project}/dashboards/${b.id}`)
    expect(gone.ok(), `remove the board ${b.name}`).toBe(true)
  }
}

for (const p of DEFAULT_POSES) {
  test(`default board: a project with runs and no board shows its data (${p.tag})`, async ({ page, request, clean }) => {
    await boardless(request, 'zz-ff-default')
    await pose(page, p)
    await page.goto('/projects/zz-ff-default/dashboards')
    await appReady(page)
    await expect(page.getByTestId('dashboards-default').or(page.getByTestId('dashboards-landing'))).toBeVisible()
    await page.waitForLoadState('networkidle')
    await shot(page, `default-board-${p.tag}`)

    await expect(page.getByTestId('dashboards-default')).toBeVisible()
    const header = page.getByTestId('dashboards-landing-header')
    await expect(header.getByRole('heading', { level: 1 })).toHaveText('Last test runs')
    await expect(header).toContainText('default view, not saved')
    await expect(page.getByTestId('dashboard-grid')).toBeVisible()
    await expect(page.locator('[data-testid^="widget-"]').first()).toBeVisible()
    await expect(page.getByText('No dashboards yet')).toHaveCount(0)
    await expect(page.getByTestId('default-board-save')).toHaveText('Save as my dashboard')
    await expect(page.getByTestId('new-dashboard')).toBeVisible()
    await noSidewaysScroll(page)
    await axeClean(page, `the default board ${p.tag}`)
    expect(await boardsOf(request, 'zz-ff-default'), 'the visit writes nothing').toEqual([])
    clean('the default board')
  })
}

for (const p of [DEFAULT_POSES[0]!, DEFAULT_POSES[4]!]) {
  test(`default board: "Save as my dashboard" opens the personal copy (${p.tag})`, async ({ page, request, clean }) => {
    await boardless(request, 'zz-ff-default-save')
    await pose(page, p)
    await page.goto('/projects/zz-ff-default-save/dashboards')
    await appReady(page)
    await page.getByTestId('default-board-save').click()
    await expect(page).toHaveURL(/\/projects\/zz-ff-default-save\/dashboards\/[^/]+$/)
    await expect(page.getByTestId('dashboard-grid')).toBeVisible()
    await page.waitForLoadState('networkidle')
    await shot(page, `default-board-saved-${p.tag}`)
    expect((await boardsOf(request, 'zz-ff-default-save')).map((b) => b.name)).toEqual(['Last test runs'])
    clean('the saved board')
    await boardless(request, 'zz-ff-default-save')
  })
}

// ── fix-filter-card-and-chrome-rest, R10 (C11): the editor's two panels, which
// take turns in the aside, are headed at level 2. With TOR_SHOTS_DIR set each
// panel is shot (A18: both sides by this recipe) before the cell asserts, and
// its sum and axe's whole list are logged.

async function panelShot(page: Page, name: string) {
  const dir = process.env.TOR_SHOTS_DIR
  if (!dir) return
  const side = process.env.TOR_SHOTS_SIDE ?? 'after'
  mkdirSync(join(dir, side), { recursive: true })
  await page.mouse.move(0, 0)
  await page.waitForTimeout(700)
  const png = await page.locator('aside.panel').screenshot({ path: join(dir, side, `${name}.png`), animations: 'disabled', caret: 'hide' })
  const axe = await new AxeBuilder({ page }).analyze()
  console.log(`shot ${side}/${name}.png commit=${process.env.TOR_SHOTS_COMMIT ?? ''} sha256=${createHash('sha256').update(png).digest('hex')} axe=${JSON.stringify(axe.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`))}`)
}

for (const scheme of ['light', 'dark'] as const) {
  for (const width of [1024, 1440]) {
    test(`C11: the editor's panels are headed at level 2 (${width}, ${scheme}): axe's heading-order is clean with the settings and with a widget selected`, async ({ page, baseURL, clean }) => {
      const base = baseURL!
      await unseedBoards(base, /^Last test runs/)
      const board = await seedBoard(base, 'last-test-runs')
      const headingOrder = async () =>
        (await new AxeBuilder({ page }).withRules(['heading-order']).analyze()).violations.flatMap((v) => v.nodes.map((n) => n.target.join(' ')))
      try {
        await page.setViewportSize({ width, height: 900 })
        await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
        await page.goto(`/projects/demo/dashboards/${board.id}/edit`)
        await appReady(page)
        const settings = page.getByTestId('dashboard-settings')
        await expect(settings).toBeVisible()
        await page.waitForLoadState('networkidle')
        await panelShot(page, `panel-settings-${width}-${scheme}`)
        expect.soft(await headingOrder(), 'the settings panel: heading-order').toEqual([])
        await expect.soft(settings.getByRole('heading', { level: 2 }), 'the settings panel is headed at level 2').toHaveText('Dashboard settings', { timeout: 1000 })

        await page.locator('[data-testid^="builder-config-"]').first().click()
        const config = page.getByTestId('widget-config')
        await expect(config).toBeVisible()
        await page.waitForLoadState('networkidle')
        await panelShot(page, `panel-widget-${width}-${scheme}`)
        expect.soft(await headingOrder(), 'the widget panel: heading-order').toEqual([])
        await expect.soft(config.getByRole('heading', { level: 2 }), 'the widget panel is headed at level 2').toContainText('Widget', { timeout: 1000 })
        clean('the editor\u2019s panels')
      } finally {
        await unseedBoards(base, /^Last test runs/)
      }
    })
  }
}
