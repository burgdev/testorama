/**
 * ds-nav-back-race (add-design-system S-N, task N.8): the double-Back
 * race and the Forward contracts (§7.3, the S2-fixed semantics):
 *
 *  - two Back presses 30ms apart close EXACTLY two layers, the URL is
 *    unchanged, history.length unchanged, the surface not remounted
 *    (the settle-flag window: a second Back during the revert is one
 *    more close);
 *  - Back then Forward quickly: one layer closed, no navigation;
 *  - Forward closes non-URL layers and NAVIGATES (it behaves like a
 *    route change — the transient close), never eating a press;
 *  - a dirty layer BLOCKS Forward with the inline ask and never
 *    auto-replays; its Discard closes the layer and replays the
 *    blocked traversal with the original delta.
 */
import { test, expect } from './helpers'

const DIALOG = '/_styleguide?s=TorDialog'

/** the three non-URL layers: dialog-1 (modal) → dialog-2 (modal) →
 *  popover (non-modal above both) */
async function stackThree(page: import('@playwright/test').Page): Promise<void> {
  await page.getByTestId('sg-dialog-stack-open').click()
  await expect(page.getByTestId('sg-dialog-stack-1')).toBeVisible()
  await page.getByTestId('sg-dialog-stack-confirm').click()
  await expect(page.getByTestId('sg-dialog-stack-2')).toBeVisible()
  await page.getByTestId('sg-dialog-stack-pop').click()
  await expect(page.locator('[role="dialog"][aria-label="What deletion does"]')).toBeVisible()
  await expect(page.locator('[data-tor-layer]')).toHaveCount(3)
}

/** the §7.3 ladder needs an IN-APP entry beneath (a page load's first
 *  entry sits on about:blank — a cross-document Back no guard can
 *  intercept, the stated first-entry limit). The f key pushes one:
 *  the zen entry is the base the guards cancel back to. */
async function seedBaseEntry(page: import('@playwright/test').Page): Promise<void> {
  await page.keyboard.press('f')
  await expect(page).toHaveURL(/zen=1/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
}

test('the double-Back race: two Backs 30ms apart close exactly two layers', async ({ page, clean }) => {
  await page.goto(DIALOG)
  await expect(page.getByTestId('sg-section-tor-dialog')).toBeVisible()
  await seedBaseEntry(page)
  await stackThree(page)
  const url = page.url()
  const historyLength = await page.evaluate(() => window.history.length)
  // a mount mark on the section root: closing layers must not remount
  await page.evaluate(() => {
    const root = document.querySelector('[data-testid="sg-section-tor-dialog"]') as HTMLElement
    ;(root as unknown as Record<string, string>).__torRaceMark = 'alive'
  })

  const first = page.goBack()
  await page.waitForTimeout(30)
  const second = page.goBack()
  await Promise.all([first, second])

  await expect(page.locator('[data-tor-layer]')).toHaveCount(1) // exactly two closed
  await expect(page.getByTestId('sg-dialog-stack-1')).toBeVisible() // the bottom dialog stays
  expect(page.url()).toBe(url) // the URL never moved
  expect(await page.evaluate(() => window.history.length)).toBe(historyLength)
  // not remounted: the identity mark survived
  const mark = await page.evaluate(
    () => (document.querySelector('[data-testid="sg-section-tor-dialog"]') as unknown as Record<string, string>).__torRaceMark,
  )
  expect(mark).toBe('alive')
  clean('double-back race')
})

test('Back then Forward quickly: one layer closed, no navigation', async ({ page, clean }) => {
  await page.goto(DIALOG)
  await expect(page.getByTestId('sg-section-tor-dialog')).toBeVisible()
  await seedBaseEntry(page)
  await stackThree(page)
  const url = page.url()

  const back = page.goBack()
  await page.waitForTimeout(20)
  const forward = page.goForward()
  await Promise.all([back, forward])

  await expect(page.locator('[data-tor-layer]')).toHaveCount(2) // exactly one closed
  expect(page.url()).toBe(url) // no navigation — the Forward had no entry to eat
  clean('back + forward sibling race')
})

test('Forward closes non-URL layers and NAVIGATES (a clean stack never blocks it)', async ({ page, clean }) => {
  await page.goto(DIALOG)
  await expect(page.getByTestId('sg-section-tor-dialog')).toBeVisible()
  // A (no zen) → f pushes ?zen=1 (entry B) → Back lands on A for real
  await page.keyboard.press('f')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page).toHaveURL(/zen=1/)
  await page.goBack()
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await expect(page).not.toHaveURL(/zen=1/)

  // a non-URL layer open at A: Forward must PASS (it behaves like a
  // route change — the transient close) and actually navigate
  await page.getByTestId('sg-dialog-form-open').click()
  await expect(page.getByTestId('sg-dialog-form')).toBeVisible()
  await page.goForward()
  await expect(page).toHaveURL(/zen=1/) // navigated
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page.getByTestId('sg-dialog-form')).toHaveCount(0) // transient-closed
  await expect(page.locator('[data-tor-layer]')).toHaveCount(0)
  // exit zen to leave a clean shell for the next test
  await page.keyboard.press('Escape')
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  clean('forward closes non-url layers and navigates')
})

test('a dirty layer blocks Forward with the inline ask; Discard replays the blocked traversal', async ({ page, clean }) => {
  await page.goto(DIALOG)
  await expect(page.getByTestId('sg-section-tor-dialog')).toBeVisible()
  // entry B = zen on; back to A with a DIRTY dialog open
  await page.keyboard.press('f')
  await expect(page).toHaveURL(/zen=1/)
  await page.goBack()
  await expect(page).not.toHaveURL(/zen=1/)

  await page.getByTestId('sg-dialog-dirty-open').click()
  await expect(page.getByTestId('sg-dialog-dirty')).toBeVisible()
  await page.getByTestId('sg-dialog-dirty-input').fill('unsaved edit')

  // Forward: the dirty layer blocks it — the ask shows, nothing moves
  await page.goForward()
  await expect(page.getByTestId('tor-dialog-ask')).toBeVisible()
  await expect(page).not.toHaveURL(/zen=1/)
  await expect(page.getByTestId('sg-dialog-dirty')).toBeVisible()

  // Discard: the layer closes and the blocked traversal REPLAYS (the
  // original delta — never a push): we land on the zen entry
  await page.locator('[data-ask-discard]').click()
  await expect(page.getByTestId('sg-dialog-dirty')).toHaveCount(0)
  await expect(page).toHaveURL(/zen=1/)
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)

  // keep-editing does NOT replay: rebuild and decline instead
  await page.goBack() // real traversal (stack clean) → off zen
  await expect(page).not.toHaveURL(/zen=1/)
  await page.getByTestId('sg-dialog-dirty-open').click()
  await page.getByTestId('sg-dialog-dirty-input').fill('another edit')
  await page.goForward()
  await expect(page.getByTestId('tor-dialog-ask')).toBeVisible()
  await page.locator('[data-ask-keep]').click()
  await expect(page.getByTestId('tor-dialog-ask')).toHaveCount(0)
  await expect(page.getByTestId('sg-dialog-dirty')).toBeVisible()
  await expect(page).not.toHaveURL(/zen=1/) // nothing replayed
  // close the dirty dialog through its own ask (Esc re-opens it)
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('tor-dialog-ask')).toBeVisible()
  await page.locator('[data-ask-discard]').click()
  await expect(page.getByTestId('sg-dialog-dirty')).toHaveCount(0)
  // THE FIX-ROUND URL ASSERTION this journey used to stop short of
  // (the review's cross-context repro: Keep declined the Forward, but
  // the stale blocked delta survived — a later ✕/Esc-initiated
  // Discard adopted the dead ask and replayed go(+1), so the URL
  // silently GAINED &zen=1). Keep now clears the blocked traversal
  // and the ✕-initiated Discard arms no replay of its own: the URL
  // must still be exactly where it was.
  await expect(page).not.toHaveURL(/zen=1/)
  clean('dirty forward block + replay rule')
})
