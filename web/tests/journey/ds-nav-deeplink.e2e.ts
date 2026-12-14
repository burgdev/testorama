/**
 * ds-nav-deeplink (add-design-system S-N, task N.8): the first-entry
 * rule (§7.3) and the URL-backed states' reopen law (§7.4).
 *
 * A shared `?fs=` link opened as the tab's FIRST entry (a fresh page
 * load) seeds a base entry beneath itself: Back lands on the OVERVIEW
 * state (the report's twin: the section, fullscreen closed), a second
 * Back leaves. Deep links reopen every URL-backed state: the sheet
 * (?sg-sheet=) and zen (?zen=1) open on load without a click.
 */
import { test, expect } from './helpers'

test('a first-entry ?fs= deep link: Back lands on the overview state, the second Back leaves', async ({ page, clean }) => {
  await page.goto('/_styleguide?s=TorFullscreen&fs=fixture:demo')
  await expect(page.getByTestId('tor-fullscreen')).toBeVisible()
  await expect(page).toHaveURL(/fs=fixture:demo/)

  // Back 1: the seeded base — the section WITHOUT the fullscreen (the
  // overview state), not a page leave
  await page.goBack()
  await expect(page.getByTestId('tor-fullscreen')).toHaveCount(0)
  await expect(page).not.toHaveURL(/fs=/)
  await expect(page.getByTestId('sg-section-tor-fullscreen')).toBeVisible()

  // Back 2: leaves the app (the history before the styleguide)
  await page.goBack()
  await expect(page).not.toHaveURL(/_styleguide/)
  clean('first-entry fs deep link')
})

test('a first-entry fs+zen deep link seeds ONE base: Back drops both, landing on the overview', async ({ page, clean }) => {
  await page.goto('/_styleguide?s=TorFullscreen&fs=fixture:demo&zen=1')
  await expect(page.getByTestId('tor-fullscreen')).toBeVisible()
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await page.goBack()
  // the seed's base dropped BOTH deep-link flags at once
  await expect(page.getByTestId('tor-fullscreen')).toHaveCount(0)
  await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
  await expect(page.getByTestId('sg-section-tor-fullscreen')).toBeVisible()
  clean('first-entry fs+zen seed')
})

test('deep links reopen every URL-backed state', async ({ page, clean }) => {
  // the sheet: ?sg-sheet= opens the selection without a click
  await page.goto('/_styleguide?s=TorSheet&sg-sheet=ci-nightly%231')
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await expect(page.getByTestId('sg-sheet-selected')).toHaveText('ci-nightly#1')
  clean('sheet deep link')

  // zen: ?zen=1 boots the surface chrome-off (the pill is scoped to
  // the shell — the section's preview copy carries the same testid)
  await page.goto('/_styleguide?s=TorZenPill&zen=1')
  await expect(page.locator('.shell')).toHaveClass(/is-zen/)
  await expect(page.locator('.shell [data-testid="tor-zen-exit"]')).toBeVisible()
  // and the fullscreen again (the shareable artifact link)
  await page.goto('/_styleguide?s=TorFullscreen&fs=fixture:demo')
  await expect(page.getByTestId('tor-fullscreen')).toBeVisible()
  clean('zen + fs deep links reopen')
})
