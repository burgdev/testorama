/**
 * Journeys: preferences (add-settings-redesign R1 — the prefs sync
 * surface on a REAL server).
 *
 * This harness runs the scratch server in auth=none (the anonymous
 * principal), so this journey pins the ANONYMOUS world end-to-end: the
 * /preferences home renders for every auth state, instant apply works
 * with the "Saved in this browser" status line, picks persist across a
 * reload through the local bucket, the legacy /settings?section= link
 * redirects, and Reset preferences returns every value to its default
 * (the server-lacking reset path — the anonymous write walls keep the
 * server row empty, so nothing resurrects).
 *
 * The LOGIN-SESSION halves of the contract (server-wins hydration,
 * pending offline writes, first-sign-in seeding, the
 * reset-not-resurrected wake-up sync, two same-owner tabs, sign-out
 * reset) are pinned case-by-case in web/tests/prefsStore.spec.ts — the
 * §3.3 unit contract — until the journey harness can seed login
 * sessions (an auth-mode scratch server).
 */
import { test, expect, appReady } from './helpers'

test('preferences: the home, instant apply, persistence, the legacy redirect, reset', async ({ page, clean }) => {
  // 1. the legacy link redirects to the personal home (replace, no
  //    history entry for the old URL)
  await page.goto('/settings?section=preferences')
  await appReady(page)
  await expect(page).toHaveURL(/\/preferences\/appearance$/)

  // 2. the page: the rail's Preferences + This browser groups; the
  //    Account group is ABSENT for the anonymous visitor
  await expect(page.getByRole('heading', { name: 'Appearance' })).toBeVisible()
  await expect(page.getByRole('navigation', { name: 'Preferences sections' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Connection & data' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Profile & password' })).toHaveCount(0)

  // 3. instant apply: a theme pick flips data-theme AT ONCE (no save
  //    control exists) and the status line reads the local save state
  await expect(page.getByTestId('prefs-sync-line')).toContainText('Saved in this browser')
  await page.getByTestId('pref-theme').getByRole('radio', { name: 'Dark' }).click()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  await expect(page.getByTestId('prefs-sync-line')).toBeVisible()

  // 4. persistence through the local bucket: a reload keeps the pick
  //    (the boot snapshot reads the bucket before paint — no flash)
  await page.reload()
  await appReady(page)
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  await expect(page.getByTestId('pref-theme').getByRole('radio', { name: 'Dark' })).toHaveAttribute('aria-checked', 'true')
  clean('theme pick persisted across reload')

  // 5. the sync-status chip on Connection & data reads the same state
  await page.goto('/preferences/connection')
  await appReady(page)
  await expect(page.getByTestId('pref-sync-status')).toContainText('Saved in this browser')

  // 6. the anonymous write walls hold: the UI never even asked the
  //    server to store prefs (the bucket IS the store here) — and a
  //    reset returns every value to its default (the control lives on
  //    Connection & data; the check returns to Appearance)
  await page.goto('/preferences/connection')
  await appReady(page)
  await page.getByTestId('pref-reset').click()
  await page.getByTestId('pref-reset-confirm').click()
  await page.goto('/preferences/appearance')
  await appReady(page)
  await expect(page.locator('html')).toHaveAttribute('data-theme', /(light|dark)/) // system again — either resolves
  await expect(page.getByTestId('pref-theme').getByRole('radio', { name: 'Follow system' })).toHaveAttribute('aria-checked', 'true')
  // and the reset PERSISTS (the anonymous row never resurrects)
  await page.reload()
  await appReady(page)
  await expect(page.getByTestId('pref-theme').getByRole('radio', { name: 'Follow system' })).toHaveAttribute('aria-checked', 'true')
  clean('preferences reset')
})
