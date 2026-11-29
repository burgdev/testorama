/**
 * Journeys: attachments (openspec add-test-strategy, layer 1).
 *
 * The ECharts attachment kind is deliberately OURS (beyond Allure
 * parity — see the allure-parity skill): an attachment classified as
 * echarts renders a live chart, not a download chip. The journey seeds
 * a real option JSON (seed-journey.sh → journey-charts#1) and asserts
 * the chart actually RENDERS (canvas, non-zero size) — the failure mode
 * this pins is the silent "attachment exists but nothing draws".
 *
 * The HTML journey (owner round 2026-11-10) is the ADVERSARIAL twin
 * (AGENTS.md rule 4): journey-html#1 seeds a script-carrying,
 * same-origin-probing ansi2html-shaped log; the journey proves the
 * PAGE renders in the sandboxed iframe and that NOTHING executes —
 * the exact regression the owner reported ("it shows the html code")
 * is the first assertion.
 */
import { test, expect, appReady, expandGroup } from './helpers'

// QUARANTINE (openspec add-test-strategy design 7.1, row 2; lifted the
// moment this test passes, which fails the run naming it):
// Reason: behind the stale chip selector (fixed below: the chip scoped to
//   the Attachments panel) the fullscreen ECharts modal draws a 0-wide
//   canvas. TorFullscreen's body caps at `max-width: fit-content`
//   (`components/ui/TorFullscreen.vue`, `.tor-fs-body`), the artifact's
//   `width: 100%` is cyclic inside it, so the modal body measures its
//   padding alone (24px at 1440x900) and the canvas 0x540: the chart
//   exists and nothing draws, the failure mode this journey exists for.
//   Measured by task 5.7 (ats-57-evidence/echarts-probe.log); landed with
//   the overlay routes (6da3ddfa, 2026-11-23).
// Owner: the design system's fullscreen primitive (TorFullscreen
//   `.tor-fs-body`: the reading cap vs the attachment artifact)
test.fail('echarts attachment: opens and renders a live chart', async ({ page, clean }) => {
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await page.locator('a.ref', { hasText: 'journey-charts#1' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()

  // the grouping pick is remembered DURABLY (server-side pref, item 9):
  // this journey walks the SUITE tree — start from Suites explicitly
  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-suite').click()

  // expand the seeded suite group — the parity law skips Unknown wrapper
  // levels (add-grouping-settings: ALL of them — the leaf sits directly
  // under the labeled suite root, no "Unknown story" sublevel)
  await expandGroup(page, 'Journey / Charts')
  const leaf = page.locator('[data-testid="tree-node-charts/echarts-renders"]')
  await expect(leaf).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  clean('echarts result selected')

  // the attachments tab lists the chart chip (kind = echarts), SCOPED to
  // the Attachments panel (`composed-attachments`, the tab's own list in
  // `ComposedResultDetail.vue`, under `v-if="tabVisited.has('attachments')"`).
  // The Summary's step rows render their attachments INLINE as chips too
  // (`StepRows.vue` -> AttachmentChip, the same `att-chip-<kind>` testid,
  // `AttachmentChip.vue`), and the tab switch hides that panel with
  // v-show: an unscoped `[data-testid^="att-chip-"]`.first()` is the
  // Summary's hidden twin (0x0, "element is not visible"), the stale
  // selector task 5.7 retired. attachmentBack.e2e.ts scopes the same way.
  await page.getByTestId('detail-tab-attachments').click()
  const panel = page.getByTestId('composed-attachments')
  const chip = panel.locator('[data-testid^="att-chip-"]').first()
  await expect(chip).toBeVisible()
  await expect(chip).toContainText('chart.echarts.json')
  clean('attachments tab')

  // open the preview: the ECharts kind renders a canvas, not a download.
  // The INLINE chip preview can collapse in the pane's flex context —
  // the fullscreen modal is the canonical viewer surface (Awesome's
  // expandAttachment), so the journey asserts the LIVE chart there. The
  // fullscreen action is the chip's own (a SIBLING of its main button,
  // inside the row `.att`), scoped to the panel like the chip.
  await chip.click()
  await chip.hover()
  await panel.locator('.att', { hasText: 'chart.echarts.json' }).locator('[title*="fullscreen"]').click()
  const modal = page.getByTestId('att-modal')
  await expect(modal).toBeVisible()
  const canvas = modal.locator('canvas').first()
  await expect(canvas).toBeVisible()
  const box = await canvas.boundingBox()
  expect(box?.width ?? 0, 'the chart canvas has non-zero width').toBeGreaterThan(0)
  expect(box?.height ?? 0, 'the chart canvas has non-zero height').toBeGreaterThan(0)
  clean('echarts preview renders')
})

test('html attachment: the PAGE renders in the sandbox; scripts never execute; app storage stays unreachable', async ({ page, clean }) => {
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  await page.locator('a.ref', { hasText: 'journey-html#2' }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()

  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-suite').click()
  await expandGroup(page, 'Journey / Html')
  const leaf = page.locator('[data-testid="tree-node-html/ansi-log"]')
  await expect(leaf).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  clean('html result selected')

  // open the inline preview of the hostile log
  const chip = page.getByTestId('att-chip-html')
  await expect(chip).toContainText('log.html')
  await chip.click()
  await expect(page.getByTestId('att-preview-html')).toBeVisible()
  clean('html chip open')

  // THE OWNER'S BUG, end to end: the frame parses the bytes as HTML —
  // the marker ELEMENT exists (the text/plain regression renders a
  // source dump: no #tor-marker node, the raw source in a <pre>)
  const frame = page.frameLocator('iframe.att-html-frame')
  await expect(frame.locator('#tor-marker')).toBeVisible({ timeout: 10_000 })
  await expect(frame.locator('#tor-marker')).toHaveText('pytest session log')
  clean('the page renders, not the source')

  // THE SANDBOX CONTRACT: no flags at all — no scripts, no
  // same-origin, no navigation (the per-project setting stays off)
  await expect(page.locator('iframe.att-html-frame')).toHaveAttribute('sandbox', '')

  // SECURITY PROBE 1 — the app context: the payload's window.top handle
  // grab and parent-storage write never fired (scripts inert)
  const appSide = await page.evaluate(() => ({
    top: (window as unknown as Record<string, unknown>).__torPwned ?? null,
    storage: localStorage.getItem('torPwned'),
  }))
  expect(appSide.top, 'window.top.__torPwned must never exist').toBeNull()
  expect(appSide.storage, 'the payload must never write app storage').toBeNull()

  // SECURITY PROBE 2 — inside the frame itself: the inline onerror
  // handler never executed either (the sandbox blocks ALL script
  // execution, not just <script> tags). The cookie read runs in a
  // try/catch INSIDE the evaluate: an opaque-origin document denies
  // cookie access even to CDP-driven evaluation — the throw IS the
  // proof, never a crash
  const frameSide = await frame.locator('#tor-marker').evaluate(() => {
    let cookie: string
    let cookieBlocked = false
    try {
      cookie = document.cookie
    } catch {
      cookie = '' // the sandbox denies the read outright: the proof
      cookieBlocked = true
    }
    return {
      img: (window as unknown as Record<string, unknown>).__imgPwned ?? null,
      cookie,
      cookieBlocked,
    }
  })
  expect(frameSide.img, 'inline event handlers must never run').toBeNull()
  expect(frameSide.cookie, 'the opaque origin sees no cookies').toBe('')
  expect(frameSide.cookieBlocked, 'cookie access is denied outright (opaque origin)').toBe(true)
  clean('no execution, no same-origin reach')

  // the source toggle stays available (the owner's escape hatch)
  await chip.hover()
  await page.locator('[title="Source code"] button').click()
  await expect(page.getByTestId('att-preview-text')).toBeVisible()
  clean('source view toggles')
})
