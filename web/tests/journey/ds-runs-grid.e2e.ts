/**
 * ds-runs-grid (add-ui-page-anatomy task 2.A1; the second fix round's
 * P1-A and P1-B): the grouped Test runs grid AT THE WIDE TIER (1024 and
 * up) is one semantic table whose every run row is a row of cells:
 *
 *   cells    in each grouped run row, cell n's left edge equals header
 *            n's left edge, and every cell computes as a table-cell (two
 *            adjacent `td`s styled `display: flex` were wrapped into one
 *            anonymous cell by the browser's table fixup: the triage
 *            chips stacked under the ref, every value after one column
 *            left, the rows 68 against the flat table's 45)
 *   height   a grouped run row is the flat table's row height (the
 *            identity cell reads the flat table's refcell rhythm)
 *   count    the multi-key header counts RUNS, never the group total as
 *            test runs (P1-B: "16 test runs · in 4 groups"), and the
 *            multi-key heads read the verdict key as the palette's word
 *
 * THE MULTI-KEY GRID IS NESTED (fix-journey-preexisting-reds): since
 * improve-dashboards (b4a617ca; web-ui-shell "The Test runs list nests
 * its groups by level") a grouping renders TestRunGroupedList.vue's grid
 * ([data-testid="grouped-runs"]): one collapsible head per level
 * (tr.ghead, its data-level, a leaf's .leaf), the rows under an open
 * leaf — never the flat table's tr.tor-list-row.
 *
 * The seeded demo project carries the journey's runs (16 in 3 verdict
 * groups; 16 in 4 verdict-lifecycle groups); no API writes.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'

/** the grouped grid's run rows: each cell's left edge against the header's */
async function gridGeometry(page: Page) {
  return page.evaluate(() => {
    const table = document.querySelector('[data-testid="grouped-runs"] table')!
    const ths = [...table.querySelectorAll('thead th')]
    const thX = ths.map((t) => Math.round(t.getBoundingClientRect().left))
    const rows = [...table.querySelectorAll('tr.grow[data-testrun]')].map((tr) => {
      const tds = [...tr.querySelectorAll('td')]
      return {
        ref: tr.querySelector('.ref')?.textContent?.trim() ?? '',
        h: Math.round(tr.getBoundingClientRect().height * 10) / 10,
        cells: tds.length,
        tdX: tds.map((t) => Math.round(t.getBoundingClientRect().left)),
        displays: [...new Set(tds.map((t) => getComputedStyle(t).display))],
        titled: !!tr.querySelector('.reftitle'),
      }
    })
    return { thX, heads: ths.slice(1).map((t) => t.textContent?.trim()), rows }
  })
}

test('Test runs grouped at 1440: every run row is cells under their headers (P1-A) and the flat table\'s height; the header counts runs (P1-B)', async ({ page }) => {
  await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict`)
  await appReady(page)
  await page.waitForSelector('[data-testid="grouped-runs"] table')
  await page.locator('[data-testid^="group-toggle-"]').first().click()
  await page.waitForSelector('tr.grow[data-testrun]')
  const g = await gridGeometry(page)
  expect(g.rows.length, 'grouped@1440: the first group\'s runs render as rows').toBeGreaterThanOrEqual(5)
  // the labeled columns after the chevron column
  expect(g.heads).toEqual(['Test run', 'Triage', 'Started', 'Duration', 'Run totals', 'Pass'])
  for (const row of g.rows) {
    expect(row.cells, `grouped@1440: ${row.ref}: seven cells`).toBe(7)
    expect(row.displays, `grouped@1440: ${row.ref}: every cell computes as a table-cell`).toEqual(['table-cell'])
    row.tdX.forEach((x, i) => {
      expect(Math.abs(x - g.thX[i]!), `grouped@1440: ${row.ref}: cell ${i} sits under header ${i} (${x} against ${g.thX[i]})`).toBeLessThanOrEqual(1)
    })
  }
  // the group value reads as the palette's word (the second fix round's P2)
  await expect(page.locator('.ghead .gval', { hasText: 'no results' })).toHaveCount(1)
  await expect(page.locator('.ghead .gval', { hasText: 'no-results' })).toHaveCount(0)
  // the flat table's row height at the same tier: the grouped rows are it
  await page.goto(`/projects/${PROJECT}/testruns`)
  await appReady(page)
  await page.waitForSelector('[data-testid="testrun-table"] tbody.vwin tr[data-testrun]')
  const flat = await page.evaluate(() =>
    [...document.querySelectorAll('[data-testid="testrun-table"] tbody.vwin tr[data-testrun]')].map((tr) => ({
      titled: !!tr.querySelector('.reftitle'),
      h: Math.round(tr.getBoundingClientRect().height * 10) / 10,
    })),
  )
  const flatTwoLine = Math.max(...flat.filter((r) => r.titled).map((r) => r.h))
  const flatOneLine = Math.min(...flat.filter((r) => !r.titled).map((r) => r.h))
  for (const row of g.rows) {
    const want = row.titled ? flatTwoLine : flatOneLine
    expect(Math.abs(row.h - want), `grouped@1440: ${row.ref}: the row is the flat table's height (${row.h} against ${want})`).toBeLessThanOrEqual(1)
  }
  expect(flatTwoLine, 'flat@1440: the two-line pitch is about 45').toBeGreaterThan(40)
  expect(flatTwoLine).toBeLessThan(50)
})

test('Test runs grouped by two keys at 1440: the header counts the runs (P1-B), never the group total; the rows read the palette\'s word', async ({ page }) => {
  await page.goto(`/projects/${PROJECT}/testruns?group_by=verdict,lifecycle`)
  await appReady(page)
  // THE LEG (fix-journey-preexisting-reds, a STALE CELL): every grouping
  // renders the nested grid (TestRunGroupedList.vue: data-testid="grouped-runs")
  await page.waitForSelector('[data-testid="grouped-runs"] table')
  await page.waitForSelector('[data-testid="tor-page-header-count"]')
  // the expectation is the grid's own: the level-1 heads' counts sum to the
  // runs, every band opened renders the leaf heads, and the leaves are the
  // groups summing to the same runs (web-ui-shell "The grouped list tells
  // whole truths"). No number is written: the live journeys add runs to
  // the seed, so the count line is read against the table, never a constant
  const heads = () =>
    page.evaluate(() =>
      Array.from(document.querySelectorAll<HTMLElement>('[data-testid="grouped-runs"] table tr.ghead')).map((tr) => ({
        level: Number(tr.dataset.level),
        leaf: tr.classList.contains('leaf'),
        count: Number.parseInt((tr.querySelector('.gcount')?.textContent ?? '').trim(), 10) || 0,
      })),
    )
  const top = (await heads()).filter((h) => h.level === 1)
  expect(top.length, 'grouped-multi@1440: the groups render as level-1 heads').toBeGreaterThan(1)
  const runs = top.reduce((n, h) => n + h.count, 0)
  expect(runs, 'grouped-multi@1440: more runs than groups (the count is not the group total)').toBeGreaterThan(top.length)
  // open every band until every leaf head renders (the leaves are the groups)
  for (let i = 0; i < 50; i++) {
    const closed = page.locator('[data-testid="grouped-runs"] table tr.ghead:not(.leaf) .ghead-toggle[aria-expanded="false"]')
    if ((await closed.count()) === 0) break
    await closed.first().click()
  }
  await expect(page.locator('[data-testid="grouped-runs"] table tr.ghead.leaf').first()).toBeVisible()
  const leaves = (await heads()).filter((h) => h.leaf)
  const groups = leaves.length
  expect(groups, 'grouped-multi@1440: the leaf heads are the groups').toBeGreaterThan(1)
  expect(leaves.reduce((n, h) => n + h.count, 0), 'grouped-multi@1440: the leaves count the same runs as the level-1 heads (whole truths)').toBe(runs)
  const count = (await page.getByTestId('tor-page-header-count').textContent())?.replace(/\s+/g, ' ') ?? ''
  expect(count, 'the count line reads the runs').toContain(`${runs} test runs`)
  // the group total as test runs, as a whole number (13 test runs is not 3)
  expect(count, `the count line never reads the group total as test runs (${groups})`).not.toMatch(new RegExp(`\\b${groups} test runs`))
  expect(count, 'the count line counts the groups').toContain(`in ${groups} group`)
  // the group heads name the verdict key through the palette
  await expect(page.locator('[data-testid="grouped-runs"] table tr.ghead .gval', { hasText: 'no results' }).first()).toBeVisible()
  await expect(page.locator('[data-testid="grouped-runs"] table tr.ghead .gval', { hasText: 'no-results' })).toHaveCount(0)
})
