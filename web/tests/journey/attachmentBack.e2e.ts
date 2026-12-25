/**
 * fix-attachment-back — THE 390 GATES (the owner, 2026-11-22, verbatim:
 * "In mobile when i open an attachment i want to use back button to
 * close it"). S6 moved the rung onto the `?fs=att:<id>` query grammar
 * (useOverlayRoute + TorFullscreen); the walk below pins the same
 * laws on the new spelling.
 *
 * The hardware Back law of the attachment preview, walked on a phone
 * viewport (390×844, isMobile, hasTouch) against the real server:
 *
 *   back-closes    open fullscreen → hardware Back → the preview
 *                  closes and the report stays BENEATH it: same
 *                  selection (the detail sheet still open), same
 *                  scroll (the sheet's scroller unmoved)
 *   url-reopens    the URL the open produced reopens the preview on a
 *                  cold load (the reveal lands the detail on its
 *                  Attachments tab, the rung opens the chip)
 *   deep-link      a deep-linked preview URL as the FIRST history
 *                  entry: Back lands ON THE REPORT (the seeded base
 *                  entry), never off the page
 *
 * The seeded hostile-log run (journey-html#2) carries the fixture: a
 * FAILED result with an html attachment — the fullscreen preview is
 * the exact surface the owner could not Back out of.
 */
import { test, expect, isDesignedAbort } from './helpers'
import type { Page } from '@playwright/test'

const VW = 390

/** the rung's own fetch guard (mirrors helpers.ts' clean fixture —
 *  the custom 390 context bypasses the fixture page, so the designed
 *  exemptions are carried here too: the login-unavailable probe, every
 *  cancellation (`isDesignedAbort`, by failure kind), and the anonymous
 *  me/prefs 403 — auth=none has no "me", so the grouping pick's
 *  durable write is DESIGNED to answer 403 and simply not persist;
 *  the UI stays honest, nothing lies) */
function watchFetches(page: Page): string[] {
  const failures: string[] = []
  page.on('response', (r) => {
    const designed =
      (r.request().method() === 'GET' && /\/api\/v1\/auth\/sessions$/.test(r.url()) && r.status() === 503) ||
      (r.request().method() === 'PUT' && /\/api\/v1\/me\/prefs$/.test(r.url()) && r.status() === 403)
    if (r.status() >= 400 && !designed) {
      failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
    }
  })
  page.on('requestfailed', (r) => {
    if (isDesignedAbort(r.failure()?.errorText ?? '')) return
    failures.push(`NETWORK ${r.method()} ${r.url()} ${r.failure()?.errorText ?? ''}`)
  })
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
  return failures
}
/** the sheet's scrollable body (the drawer's content scroller): the
 *  LAST scrollable in document order — the same deterministic choice
 *  the pin and the read-back below both inline, so the SAME element
 *  is measured before and after the Back */

/** open the seeded result's detail at 390: the sheet posture (below
 *  wide, the selection pushes the DetailSheet) */
async function openHtmlDetail(page: Page) {
  await page.goto('/projects/demo/testruns')
  await expect(page.locator('[data-testid="bottom-bar"]:visible')).toBeVisible()
  await page.locator('a.ref', { hasText: 'journey-html#2' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  // THE 390 SPELLING OF THE GROUPING CONTROL (task 5.7, the product's
  // truth): at the compact tier the tree's head is FOLDED when the host
  // asked for the fold (`ResultsTreeSidebar.vue`: `headFolded =
  // foldHeadCompact && compactTier`, the head under
  // `v-if="!hideGroupBy && !headFolded"`; the report host passes
  // `:fold-head-compact="true"`), and the filter cluster carries Group as
  // a compact labeled dropdown over the sidebar's exposed seam
  // (`TestRunReportView.vue`: the trigger `data-testid="report-group"`,
  // its options `group-<key>` as menuitemradio, `pickCompactGroup` ->
  // `pickGroup`). The wide tier's `tree-group-by` trigger is NOT in the
  // DOM at this width: the old lines here waited 30 s for it.
  await expect(page.getByTestId('tree-group-by')).toHaveCount(0)
  // start from Suites explicitly so the walk below is deterministic. On
  // this server the pick is a PER-BROWSER preference: auth=none keeps no
  // server prefs (`GET /api/v1/me/prefs` answers an empty list, task
  // 5.1's evidence), the device bucket holds `grouping_last`
  // (`lib/prefs/registry.ts`), and every journey runs in a fresh
  // context, so the explicit pick is the belt to the project default's
  // braces
  await page.getByTestId('report-group').click()
  await page.getByTestId('group-suite').click()
  // the pick closed the menu: a fact, never the clock (the options leave
  // the DOM when the popover's exit fade ends; report.e2e.ts's grouping
  // journey names the measurement)
  await expect(page.getByTestId('group-suite')).toHaveCount(0)
  const group = page.locator('[data-testid="tree-node-Journey / Html"]')
  await expect(group).toBeVisible()
  const state = await group.getAttribute('aria-expanded')
  if (state !== 'true') await group.click()
  const leaf = page.locator('[data-testid="tree-node-html/ansi-log"]')
  await expect(leaf).toBeVisible()
  await leaf.click()
  // the compact posture: the DETAIL SHEET owns the screen
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
}

/** the fullscreen preview over the open detail (the owner's flow:
 * attachment → open fullscreen). Scoped to the Attachments PANEL's
 * chip ROW — the panel holds exactly one attachment, and the actions
 * (the fullscreen span among them) are SIBLINGS of the chip's main
 * button, so the row (.att) is the scope that contains both */
async function openAttachmentFullscreen(page: Page) {
  await page.getByTestId('detail-tab-attachments').click()
  const chip = page.getByTestId('composed-attachments').locator('.att', { hasText: 'log.html' })
  await expect(chip).toContainText('log.html')
  // fix-narrow-tier-overflow, item 3: the fullscreen verb carries its own name (the wrapper's title is gone)
  await chip.locator('button[title*="fullscreen"]').click()
  await expect(page.getByTestId('att-modal')).toBeVisible()
}

test('the attachment preview at 390: Back closes it onto the intact report; the URL reopens it; a deep link + Back stays on the report', async ({ browser }) => {
  const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const context = await browser.newContext({
    baseURL,
    viewport: { width: VW, height: 844 },
    hasTouch: true,
    isMobile: true,
  })
  const page = await context.newPage()
  const failures = watchFetches(page)

  // ── 1. BACK CLOSES ONTO THE INTACT REPORT ─────────────────────────────
  await openHtmlDetail(page)
  // same scroll: pin the sheet's own scroller, by name, on the tab the
  // preview opens from, and read the SAME element after the Back (a sweep for
  // "the last overflowing element" reads whatever the open tab holds). The
  // one-attachment tab fits a phone's height, so the window is made short for
  // this leg: a position of 0 would survive anything
  await page.getByTestId('detail-tab-attachments').click()
  await expect(page.getByTestId('composed-attachments')).toBeVisible()
  await page.setViewportSize({ width: VW, height: 300 })
  const scroller = page.getByTestId('detail-sheet').locator('.rp-detail')
  const scrolled = await scroller.evaluate((el) => {
    el.scrollTop = el.scrollHeight
    return el.scrollTop
  })
  expect(scrolled, 'the sheet has a scroll position to keep').toBeGreaterThan(0)
  await openAttachmentFullscreen(page)
  const sharedUrl = page.url()
  expect(new URL(sharedUrl).searchParams.get('fs'), 'the open pushed the rung into the URL (shareable)').toMatch(/^att:/)

  await page.goBack()
  await expect(page.getByTestId('att-modal'), 'Back closed the preview').toBeHidden()
  await expect(page.getByTestId('composed-result-detail'), 'the selection survived (same report, same test)').toBeVisible()
  const afterBack = await scroller.evaluate((el) => el.scrollTop)
  expect(afterBack, 'the same scroll position survived the Back').toBe(scrolled)
  expect(failures, 'back-closes: zero failed fetches').toEqual([])
  await page.setViewportSize({ width: VW, height: 844 })

  // ── 2. THE URL REOPENS THE PREVIEW (shareable, cold load) ─────────────
  await page.goto(sharedUrl)
  await expect(page.getByTestId('att-modal'), 'the shared URL reopens the preview on load').toBeVisible({ timeout: 15_000 })
  expect(failures, 'url-reopens: zero failed fetches').toEqual([])

  // ── 3. DEEP LINK + BACK LANDS ON THE REPORT, NEVER OFF THE PAGE ──────
  // the goto above made the rung URL this page's first entry — the
  // seeded base entry must catch Back INSIDE the report
  await page.goBack()
  await expect(page.getByTestId('att-modal'), 'the preview closed').toBeHidden()
  await expect(page.getByTestId('composed-result-detail'), 'Back landed ON the report — the detail still open').toBeVisible()
  expect(new URL(page.url()).searchParams.get('fs'), 'the landed URL dropped the rung; the hash is the selection').toBeNull()
  expect(page.url(), 'still inside the report').toContain('/report')
  expect(failures, 'deep-link back: zero failed fetches').toEqual([])

  await context.close()
})
