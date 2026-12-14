/**
 * S-L visual evidence capture: the two new styleguide sections
 * (TorNewItemsPill, TorLiveDot), both themes + the 390px frame.
 * Run against the journey server:
 *   TOR_JOURNEY_BASE=http://127.0.0.1:8891 node tests/live/sections-capture.mjs
 * Shots land in .work-shots/s-l/ (gitignored evidence dir).
 */
import { chromium } from '@playwright/test'
const base = process.env.TOR_CAPTURE_BASE ?? 'http://127.0.0.1:8891'
const shots = [
  ['pill-light', '/_styleguide?s=TorNewItemsPill&sg-theme=light', null],
  ['pill-dark', '/_styleguide?s=TorNewItemsPill&sg-theme=dark', null],
  ['pill-390', '/_styleguide?s=TorNewItemsPill&sg-theme=light', { width: 390, height: 844 }],
  ['dot-light', '/_styleguide?s=TorLiveDot&sg-theme=light', null],
  ['dot-dark', '/_styleguide?s=TorLiveDot&sg-theme=dark', null],
]
const browser = await chromium.launch()
for (const [name, path, vp] of shots) {
  const page = await browser.newPage(vp ? { viewport: vp } : {})
  await page.goto(base + path, { waitUntil: 'networkidle' })
  const sec = page.locator(`[data-testid="sg-section-${name.startsWith('pill') ? 'tor-new-items-pill' : 'tor-live-dot'}"]`)
  await sec.scrollIntoViewIfNeeded()
  // the pill demo: hold 3 rows so the affordance shows in the shot
  if (name.startsWith('pill')) {
    await page.getByTestId('sg-pill-arrive-3').click().catch(() => {})
  }
  await page.waitForTimeout(400)
  await sec.screenshot({ path: `../.work-shots/s-l/${name}.png` })
  await page.close()
}
await browser.close()
console.log('captured', shots.length, 'shots')
