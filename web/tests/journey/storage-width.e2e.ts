/**
 * storage-width (openspec simplify-ui-words, design 4): the Storage
 * page's longer heads and row words leave the projects table inside its
 * card at the 1024 tier, and nothing scrolls sideways. The usage answer is
 * routed, so the figures are as wide as a large install's whatever the
 * scratch server holds. A real browser owns this: a unit DOM measures no
 * widths.
 *
 * Mutant: the narrow pane's container rule out of `StorageView.vue` (the
 * table runs past its card and the page's main column scrolls).
 *
 * The second cell pins the other half of that rule: where the table has
 * room, the trend's name stands whole. Short project ids, so that the room
 * is free at 1280 (the pane there is still under the rule's width).
 * Mutant: the trend column's `width` share out of the rule (the name is cut
 * at 1280 beside free room).
 */
import { expect, test } from './helpers'

const NOW = Date.UTC(2026, 11, 25, 12, 0, 0)
const retention = {
  attachments_large_days: 7, attachments_days: 30, raw_passed_days: 14, raw_failed_days: 180,
  result_grace_days: 30, testrun_days: 365, access_grace_days: 14, override: false, rules: 0,
}
const bytes = 5_900_000_000
const trend = ['2026-12-23', '2026-12-24'].map((day, i) => ({
  day, blob_bytes: bytes + i * 1_000_000_000, db_bytes: 1, result_rows: 1, attachment_count: 1, pinned_blob_bytes: 0,
}))
const usage = {
  scope: 'org', org_id: null, generated_at: NOW, as_of: NOW - 300_000,
  blob_bytes: bytes, blob_bytes_additive: false, pinned_blob_bytes: 0,
  db_bytes: bytes, db_bytes_method: 'page_count*page_size', result_rows: 1_234_567, attachment_count: 3,
  quota: { bytes: 0, used: bytes, pct: null, soft_pct: 0.8, over_soft: false, quota_unreachable: false },
  retention, trend,
  projects: ['mobile-checkout-experience', 'demo'].map((id) => ({
    id, blob_bytes: bytes, pinned_blob_bytes: 0, db_bytes: bytes, db_bytes_estimate: true,
    db_bytes_method: 'row-proportional-estimate', result_rows: 1_234_567, attachment_count: 3,
    quota: { bytes: 5_000_000_000, used: bytes, pct: 0.4, soft_pct: 0.8, over_soft: false, quota_unreachable: false },
    retention, trend,
  })),
  next_sweep: { estimate: true, at: new Date(NOW + 3_600_000).toISOString(), interval: '24h', anchor: '02:00', last_run_at: 0, last_outcome: '' },
}

test('the projects table stays in its card and nothing scrolls sideways at 1024', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1024, height: 900 })
  await page.route('**/api/v1/admin/usage**', (route) => route.fulfill({ json: { data: usage } }))
  await page.goto('/storage')
  await expect(page.locator('.table-pane tbody tr')).toHaveCount(2)
  await page.evaluate(() => document.fonts.ready)
  await expect
    .poll(() =>
      page.locator('.table-pane').evaluate((pane) => {
        const table = pane.querySelector('table')!.getBoundingClientRect()
        const scrollers = [...document.querySelectorAll<HTMLElement>('*')]
          .filter((el) => /auto|scroll/.test(getComputedStyle(el).overflowX) && el.scrollWidth > el.clientWidth + 1)
          .map((el) => `${el.tagName}.${el.className}`)
        return { pastTheCard: Math.max(0, Math.round(table.right - pane.getBoundingClientRect().right)), scrollers }
      }),
    )
    .toEqual({ pastTheCard: 0, scrollers: [] })
  clean('storage at 1024')
})

test('the trend name stands whole where the table has room: 1440 and 1280', async ({ page, clean }) => {
  const short = { ...usage, projects: ['mobile', 'demo'].map((id, i) => ({ ...usage.projects[i]!, id })) }
  await page.route('**/api/v1/admin/usage**', (route) => route.fulfill({ json: { data: short } }))
  for (const width of [1440, 1280]) {
    await page.setViewportSize({ width, height: 900 })
    await page.goto('/storage')
    await expect(page.locator('.table-pane tbody tr')).toHaveCount(2)
    await page.evaluate(() => document.fonts.ready)
    await expect
      .poll(
        () =>
          page.locator('.table-pane').evaluate((pane) => {
            const table = pane.querySelector('table')!.getBoundingClientRect()
            return {
              cut: [...pane.querySelectorAll<HTMLElement>('.spark-name')]
                .filter((el) => el.scrollWidth > el.clientWidth)
                .map((el) => `${el.textContent}: ${el.clientWidth} of ${el.scrollWidth}px`),
              pastTheCard: Math.max(0, Math.round(table.right - pane.getBoundingClientRect().right)),
            }
          }),
        { message: `at ${width}` },
      )
      .toEqual({ cut: [], pastTheCard: 0 })
  }
  clean('storage trend names')
})
