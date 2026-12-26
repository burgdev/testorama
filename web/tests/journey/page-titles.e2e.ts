/**
 * Journeys: page titles and the unknown address (openspec
 * add-page-titles), at 1440 and at 390.
 *
 * J1 — Test runs, then a run, then a test in it: `document.title` at
 * each step, then Back restores the run's title.
 * J2 — an unknown address at the server and one under a project: the
 * links work, axe is clean, nothing scrolls sideways.
 * The Preferences leg — the breadcrumb ends in "Preferences".
 *
 * THE EVIDENCE PAIR (never committed): PAGE_TITLES_SHOTS_DIR=<dir> keeps
 * each shot for one side, the BEFORE (the change's base) and the AFTER,
 * both by this one recipe; the run's log names each shot's sha256. The
 * shots are taken before the assertions, so the base leaves pictures.
 */
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { test, expect, appReady, enterProject, selectResultByName } from './helpers'

const SHOTS = process.env.PAGE_TITLES_SHOTS_DIR ?? ''
if (SHOTS) mkdirSync(SHOTS, { recursive: true })

const RUN_REF = 'ci-nightly#1'
const TEST_NAME = 'api/login'
const HEADING = 'Nothing at this address'
const SENTENCE = 'The link may be old or mistyped. Check the address, or go to your projects.'
const SCHEMES = ['light', 'dark'] as const

async function shot(page: Page, name: string): Promise<void> {
  const bytes = await page.screenshot({ path: test.info().outputPath(`${name}.png`), animations: 'disabled' })
  if (SHOTS) writeFileSync(join(SHOTS, `${name}.png`), bytes)
  console.log(`shot ${name}.png: ${bytes.length} bytes, sha256 ${createHash('sha256').update(bytes).digest('hex')}`)
}

/** the computed contrast of each element's text against the first painted
 *  background behind it (colors resolved by a canvas, so any CSS color
 *  form reads as sRGB) */
async function contrasts(page: Page, selectors: string[]): Promise<Record<string, number[]>> {
  return page.evaluate((list) => {
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 1
    const ctx = canvas.getContext('2d', { willReadFrequently: true })!
    const paint = (colors: string[]): number[] => {
      ctx.clearRect(0, 0, 1, 1)
      for (const c of colors) {
        ctx.fillStyle = c
        ctx.fillRect(0, 0, 1, 1)
      }
      return [...ctx.getImageData(0, 0, 1, 1).data].slice(0, 3)
    }
    const lum = (rgb: number[]) => {
      const [r, g, b] = rgb.map((v) => {
        const s = v / 255
        return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      })
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
    }
    const out: Record<string, number[]> = {}
    for (const sel of list) {
      out[sel] = [...document.querySelectorAll(sel)].map((el) => {
        const layers: string[] = []
        for (let n: Element | null = el; n; n = n.parentElement) layers.unshift(getComputedStyle(n).backgroundColor)
        const back = paint(['#fff', ...layers])
        const fore = paint([`rgb(${back.join(',')})`, getComputedStyle(el).color])
        const [hi, lo] = [lum(fore), lum(back)].sort((a, b) => b - a)
        return Math.round(((hi! + 0.05) / (lo! + 0.05)) * 100) / 100
      })
    }
    return out
  }, selectors)
}

async function axeAndContrast(page: Page, label: string, selectors: string[]): Promise<void> {
  const results = await new AxeBuilder({ page }).analyze()
  const violations = results.violations.map((v) => `${v.impact ?? 'none'} ${v.id} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`)
  const ratios = await contrasts(page, selectors)
  console.log(`axe ${label}: ${results.violations.length} violations ${JSON.stringify(violations)}; contrast ${JSON.stringify(ratios)}`)
  expect(violations, `axe ${label}`).toEqual([])
  for (const [sel, list] of Object.entries(ratios)) {
    expect(list.length, `${label}: ${sel} is on the page`).toBeGreaterThan(0)
    for (const r of list) expect(r, `${label}: contrast of ${sel}`).toBeGreaterThanOrEqual(4.5)
  }
}

async function noSidewaysScroll(page: Page, label: string): Promise<void> {
  const over = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(over, `${label}: sideways scroll`).toBeLessThanOrEqual(0)
}

/** the runs list oldest first. The newest-first list mounts only the
 *  viewport's rows, so the runs other journey files add to demo push the
 *  seeded ones (the oldest) out of it. */
const OLDEST_FIRST = 'order=created:asc'

/** the seeded run's own title, read from the listing */
async function runTitle(page: Page): Promise<string> {
  const res = await page.request.get(`/api/v1/projects/demo/testruns?limit=100&${OLDEST_FIRST}`)
  const rows = ((await res.json()) as { data: { externalRef?: string; title?: string }[] }).data
  const title = rows.find((r) => r.externalRef === RUN_REF)?.title
  expect(title, `the seeded ${RUN_REF} has a title`).toBeTruthy()
  return title!
}

for (const size of [
  { width: 1440, height: 900, touch: false },
  { width: 390, height: 844, touch: true },
]) {
  test.describe(`at ${size.width}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })

    test(`titles: Test runs, a run, a test in it, and Back (${size.width})`, async ({ page, clean }) => {
      const title = await runTitle(page)
      await page.goto(`/projects/demo/testruns?${OLDEST_FIRST}`)
      await appReady(page)
      await expect(page).toHaveTitle('Test runs · demo · Testorama')
      await page.locator('a.ref', { hasText: RUN_REF }).click()
      await expect(page.getByTestId('testrun-report')).toBeVisible()
      await expect(page).toHaveTitle(`${title} · demo · Testorama`)
      await selectResultByName(page, TEST_NAME)
      await expect(page).toHaveTitle(`${TEST_NAME} · ${title} · demo · Testorama`)
      await page.goBack()
      await expect(page).toHaveTitle(`${title} · demo · Testorama`)
      clean('titles walk')
    })

    test(`an unknown address at the server (${size.width})`, async ({ page }) => {
      const path = '/zz-nothing-here'
      for (const scheme of SCHEMES) {
        await page.emulateMedia({ colorScheme: scheme })
        const res = await page.goto(path)
        expect(res?.status()).toBe(404)
        await shot(page, `server-404-${size.width}-${scheme}`)
      }
      for (const scheme of SCHEMES) {
        await page.emulateMedia({ colorScheme: scheme })
        await page.goto(path)
        await expect(page).toHaveTitle(`${HEADING} · Testorama`)
        await expect(page.getByRole('heading', { level: 1 })).toHaveText(HEADING)
        await expect(page.getByText(SENTENCE)).toBeVisible()
        await noSidewaysScroll(page, `server ${scheme}`)
        if (size.touch) {
          for (const target of [...(await page.getByRole('link').all()), page.locator('summary')]) {
            const box = await target.boundingBox()
            expect(box?.height ?? 0, 'each control is 44px tall on a coarse pointer').toBeGreaterThanOrEqual(44)
          }
          // the marker is what says "this opens": it needs the list item
          await expect(page.locator('summary')).toHaveCSS('display', 'list-item')
        }
        await axeAndContrast(page, `server ${size.width} ${scheme}`, ['h1', 'main > p', 'main a', 'summary'])
        // the open disclosure wraps its payload: still no sideways scroll
        await page.getByText('Technical details').click()
        await expect(page.getByText('"error":"not-found"')).toBeVisible()
        await noSidewaysScroll(page, `server ${scheme}, details open`)
      }
      await page.getByRole('link', { name: 'Go to projects' }).click()
      await expect(page).toHaveURL(/\/projects$/)
      await appReady(page)
      await page.goto(path)
      await page.getByRole('link', { name: 'Go to your start page' }).click()
      await appReady(page)
      await expect(page).toHaveURL(/\/dashboards/)
    })

    test(`an unknown address under a project (${size.width})`, async ({ page, clean }) => {
      await enterProject(page, 'demo')
      const path = '/spaces/general/projects/demo/zz-nothing-here'
      for (const scheme of SCHEMES) {
        await page.emulateMedia({ colorScheme: scheme })
        await page.goto(path)
        await appReady(page)
        await expect(page.getByRole('heading', { level: 1 })).toHaveText(HEADING)
        await shot(page, `app-404-${size.width}-${scheme}`)
      }
      for (const scheme of SCHEMES) {
        await page.emulateMedia({ colorScheme: scheme })
        await page.goto(path)
        await expect(page.getByText(SENTENCE)).toBeVisible()
        await expect(page.getByRole('link', { name: 'Go to demo' })).toBeVisible()
        await expect(page).toHaveTitle(`${HEADING} · Testorama`)
        await noSidewaysScroll(page, `app ${scheme}`)
        if (size.touch) {
          // the hit area, not the box: .tor-hit draws the floor outside it
          const reach = await page.locator('.rstate-actions a').evaluateAll((links) =>
            links.map((a) => {
              const r = a.getBoundingClientRect()
              return [-21, 21].every((dy) => a.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2 + dy)))
            }),
          )
          expect(reach, 'each way out answers a 44px touch').toEqual([true, true])
        }
        await axeAndContrast(page, `app ${size.width} ${scheme}`, ['.rstate-title', '.rstate-hint', '.rstate-actions a'])
      }
      await page.getByRole('link', { name: 'Go to projects' }).click()
      await expect(page).toHaveURL(/\/projects$/)
      await page.goBack()
      await page.getByRole('link', { name: 'Go to demo' }).click()
      await expect(page).toHaveURL(/\/projects\/demo\/dashboards/)
      clean('unknown address under a project')
    })

    test(`the Preferences trail (${size.width})`, async ({ page, clean }) => {
      for (const scheme of SCHEMES) {
        await page.emulateMedia({ colorScheme: scheme })
        await page.goto('/preferences/appearance')
        await appReady(page)
        await expect(page.getByRole('heading', { level: 1 })).toHaveText('Preferences')
        await shot(page, `preferences-${size.width}-${scheme}`)
      }
      for (const scheme of SCHEMES) {
        await page.emulateMedia({ colorScheme: scheme })
        await page.goto('/preferences/appearance')
        await appReady(page)
        const leaf = page.locator('nav.crumbs [aria-current="page"]')
        await expect(leaf).toHaveText('Preferences')
        await expect(page).toHaveTitle('Appearance · Preferences · Testorama')
        await noSidewaysScroll(page, `preferences ${scheme}`)
        await axeAndContrast(page, `preferences ${size.width} ${scheme}`, ['nav.crumbs [aria-current="page"]'])
      }
      clean('preferences trail')
    })
  })
}
