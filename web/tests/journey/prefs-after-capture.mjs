/**
 * The R1 fix-round AFTER-screenshots (openspec add-settings-redesign —
 * the opus review's item 10): /preferences in both themes at 1440 and
 * 390, the sync-status line in all three states, the identity menu
 * with Preferences above Settings, and a focused rail item (the
 * focus-ring train).
 *
 * The scratch journey server is auth=none — "Saved in this browser" is
 * its REAL state. The login-session states are captured against
 * NETWORK FIXTURES (the /me probe answered kind=user, the prefs
 * GET/PUT answered by the route layer): the store, the hydration and
 * the components are the real ones running their real logic — only the
 * server's answers are fixed. Noted per shot in the evidence README.
 *
 * Usage (from web/, with the journey server up — `just _journey-serve`):
 *   node tests/journey/prefs-after-capture.mjs [base-url]
 */
import { chromium } from '@playwright/test'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.argv[2] ?? 'http://127.0.0.1:8891'
const OUT = join(import.meta.dirname, '..', '..', '..', 'openspec', 'changes', 'add-settings-redesign', 'evidence')
mkdirSync(OUT, { recursive: true })

const USER_ME = {
  data: {
    user: { id: 'shot-u1', login: 'ada', display_name: 'Ada Lovelace', is_admin: true },
    kind: 'user',
  },
}

async function fresh(browser, viewport) {
  const ctx = await browser.newContext({ viewport })
  const page = await ctx.newPage()
  await page.goto(`${BASE}/preferences`)
  await page.getByTestId('prefs-sync-line').first().waitFor()
  return { ctx, page }
}

async function shot(page, name) {
  await page.screenshot({ path: join(OUT, name), fullPage: false })
  console.log(`captured ${name}`)
}

/** the login-session fixtures: /me answers kind=user; the prefs GET
 *  answers the given rows; the PUT succeeds (synced) or aborts
 *  (offline) */
async function loginFixture(page, { rows = {}, putOk = true } = {}) {
  await page.route('**/api/v1/me', (r) => r.fulfill({ json: USER_ME }))
  await page.route('**/api/v1/me/prefs', (r) => {
    if (r.request().method() === 'PUT') {
      return putOk ? r.fulfill({ json: {} }) : r.abort()
    }
    return r.fulfill({
      json: { data: Object.entries(rows).map(([key, value]) => ({ key, value })) },
    })
  })
}

const browser = await chromium.launch()

// ── 1–4: the page in both themes at 1440 and 390 (the real anonymous
//    state; the theme pick rides the local bucket) ──────────────────
for (const [w, h, tag] of [
  [1440, 900, '1440'],
  [390, 844, '390'],
]) {
  {
    const { ctx, page } = await fresh(browser, { width: w, height: h })
    await shot(page, `after-preferences-light-${tag}.png`)
    await ctx.close()
  }
  {
    const { ctx, page } = await fresh(browser, { width: w, height: h })
    await page.getByTestId('pref-theme').getByRole('radio', { name: 'Dark' }).click()
    await page.locator('html').and(page.locator(`html[data-theme='dark']`)).waitFor().catch(() => {})
    await page.waitForTimeout(150)
    await shot(page, `after-preferences-dark-${tag}.png`)
    await ctx.close()
  }
}

// ── 5: the sync-status line in its three states (Connection & data) ──
{
  // a. SAVED — the real anonymous scratch server
  const { ctx, page } = await fresh(browser, { width: 1440, height: 900 })
  await page.goto(`${BASE}/preferences/connection`)
  await page.getByTestId('pref-sync-status').waitFor()
  await shot(page, 'after-sync-line-saved.png')
  await ctx.close()
}
{
  // b. SYNCED — login-session fixtures (network-level /me + prefs)
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  await loginFixture(page, { rows: { theme: 'dark' } })
  await page.goto(`${BASE}/preferences/connection`)
  await page.getByTestId('pref-sync-status').waitFor()
  await page.getByText('Synced to your account').first().waitFor()
  // the Account group is present for the signed-in rail — this shot
  // carries that evidence too
  await shot(page, 'after-sync-line-synced.png')
  await ctx.close()
}
{
  // c. OFFLINE — login session, the PUT aborted: a pick goes pending
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  await loginFixture(page, { rows: {}, putOk: false })
  await page.goto(`${BASE}/preferences/appearance`)
  await page.getByTestId('prefs-sync-line').first().waitFor()
  await page.getByTestId('pref-theme').getByRole('radio', { name: 'Dark' }).click()
  await page.getByText('Offline · will sync').first().waitFor()
  await shot(page, 'after-sync-line-offline.png')
  await ctx.close()
}

// ── 6: the identity menu — Preferences above Settings (login
//    session: the menu only mounts for status=user — network fixture,
//    same as the synced shot) ─────────────────────────────────────
{
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  await loginFixture(page, { rows: {} })
  await page.goto(`${BASE}/preferences`)
  await page.getByTestId('prefs-sync-line').first().waitFor()
  await page.locator('[data-testid="identity-chip"]').click()
  await page.getByText('Preferences', { exact: true }).first().waitFor()
  await page.waitForTimeout(150) // the dropdown's entrance animation
  await shot(page, 'after-identity-menu.png')
  await ctx.close()
}

// ── 7: the focused rail item (the focus-ring train covers .rail-item
//    through the global :focus-visible law — focused directly; the
//    natural tab order reaches it after the app chrome) ────────────
{
  const { ctx, page } = await fresh(browser, { width: 1440, height: 900 })
  await page.locator('.rail-item').nth(1).focus()
  await page.waitForTimeout(120)
  await shot(page, 'after-rail-focus.png')
  await ctx.close()
}

await browser.close()
writeFileSync(
  join(OUT, 'after-README.md'),
  `# R1 fix-round — after-screenshots (opus review item 10)

- after-preferences-{light,dark}-{1440,390}.png — the /preferences
  home, both themes, both widths; the REAL anonymous state of the
  journey scratch server (auth=none).
- after-sync-line-saved.png — the real anonymous sync status.
- after-sync-line-synced.png — login-session state via NETWORK
  FIXTURES (/me answered kind=user, the prefs GET answered rows, the
  PUT 200): the real store ran its real hydration; only the server's
  answers were fixed (the scratch server has no login door). The
  Account group visible in the rail is part of this shot's evidence.
- after-sync-line-offline.png — same fixtures but the PUT aborted: a
  real failed push, the real "Offline · will sync" transition.
- after-identity-menu.png — the identity menu, Preferences above
  Settings (login-session fixture as in the synced shot: the menu only
  mounts for status=user).
- after-rail-focus.png — a rail item focused directly (the global
  :focus-visible ring; no rail-specific class needed; the natural tab
  order reaches the rail after the app chrome).
`,
)
console.log('done.')
