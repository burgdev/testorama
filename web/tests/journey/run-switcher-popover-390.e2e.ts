/**
 * fix-run-switcher-popover-390 (F1): the run switcher's panel lies wholly
 * inside the viewport, at the 8px gutter, at the phone tiers, in both
 * themes. The host passes the popover engine's `shiftIntoView`; without
 * it the follower flips the panel to the trigger's right edge and it runs
 * from x -92 at 390 (negative overflow: the document stays 390 wide, so
 * the wrapper-overhang pins never saw it).
 *
 * Cells: the shell's trail on a short-titled and a long-titled testrun
 * (390 and 360, both themes), with a page scroll with the panel open at
 * 390 (Law L38's carrier scenario); the compare page's Base and Current
 * selectors and the bare mount's (?nav=0) trail once each at 390. Each cell
 * logs the trigger's rect and the wrapper's v-placement (evidence).
 */
import { test, expect, appReady, assertPanelInsideGutter } from './helpers'
import type { Browser, Page } from '@playwright/test'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const PROJECT = 'demo'
const LONG_TITLE = 'Nightly regression of the checkout, the cart and the whole payments flow on staging'

async function ensureRun(page: Page, ref: string, title: string): Promise<string> {
  const r = await page.request.post(`${BASE}/api/v1/projects/${PROJECT}/testruns`, { data: { external_ref: ref, title } })
  expect([200, 201]).toContain(r.status())
  return (await r.json()).id as string
}

async function phone(browser: Browser, width: number, theme: 'light' | 'dark'): Promise<Page> {
  const context = await browser.newContext({
    baseURL: BASE,
    viewport: { width, height: 844 },
    hasTouch: true,
    isMobile: true,
    colorScheme: theme,
  })
  const page = await context.newPage()
  await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), theme)
  return page
}

for (const theme of ['light', 'dark'] as const) {
  for (const width of [390, 360]) {
    for (const [kind, ref, title] of [
      ['short', 'rsp390-short', 'Smoke'],
      ['long', 'rsp390-long', LONG_TITLE],
    ] as const) {
      test(`the trail's switcher panel holds the 8px gutter at ${width} (${theme}, ${kind} title)`, async ({ browser }) => {
        const page = await phone(browser, width, theme)
        const id = await ensureRun(page, ref, title)
        await page.goto(`/projects/${PROJECT}/testruns/${id}/report`)
        await appReady(page)
        await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
        await assertPanelInsideGutter(page, page.getByTestId('run-switcher').first(), `trail ${kind} ${width} ${theme}`, { scroll: width === 390 })
        await page.context().close()
      })
    }
  }
}

test('the compare page selectors (Base, Current) hold the gutter at 390', async ({ browser }) => {
  const page = await phone(browser, 390, 'light')
  const id = await ensureRun(page, 'rsp390-short', 'Smoke')
  await page.goto(`/projects/${PROJECT}/testruns/${id}/compare`)
  await appReady(page)
  const triggers = page.getByTestId('run-switcher')
  await expect(triggers.first()).toBeVisible()
  const n = await triggers.count()
  expect(n, 'the Base and Current selectors').toBeGreaterThanOrEqual(2)
  for (const [i, name] of [[0, 'base'], [1, 'current']] as const) {
    await assertPanelInsideGutter(page, triggers.nth(i), `compare ${name} 390`)
  }
  await page.context().close()
})

test('the bare mount (?nav=0) trail holds the gutter at 390', async ({ browser }) => {
  const page = await phone(browser, 390, 'light')
  const id = await ensureRun(page, 'rsp390-long', LONG_TITLE)
  await page.goto(`/projects/${PROJECT}/testruns/${id}/report?nav=0`)
  const trigger = page.getByTestId('run-switcher').first()
  await expect(trigger).toBeVisible()
  await assertPanelInsideGutter(page, trigger, 'bare trail 390')
  await page.context().close()
})
