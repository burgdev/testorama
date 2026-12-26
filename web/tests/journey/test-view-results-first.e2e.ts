/**
 * Journey: the test view shows results first (openspec
 * improve-test-view-results-first, part A; design §10).
 *
 * THE `@pair` CELLS ARE THE EVIDENCE PAIR (A18, the full form): each takes
 * its shots BEFORE it asserts (the base's cell reds on the assertions: a
 * cell that asserts first leaves no picture), then asserts the screen it
 * reached. Under TOR_TV_PAIRS=<dir> every shot is kept there and the
 * side's manifest.json names the side (TOR_TV_SIDE), the commit the server
 * was built at (TOR_TV_COMMIT) and each shot's sha256. The same file runs
 * twice: `--grep @pair` against a server built at the change's base, then
 * whole against the reviewed tip.
 *
 * THE `@stepsPair` CELLS are the same pair for openspec
 * improve-test-view-steps-attachments (part B; design §10): the step tree,
 * the step link, an attachment opened in place, the attachment kinds and
 * the bare attachment page. `--grep @stepsPair` shoots either side.
 *
 * THE FIXTURE is seed-journey.sh's `--testview` block, seeded by this file
 * into a project of its own (`testview`): it is not part of the default
 * seed, so the visual key views never see it.
 */
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import AxeBuilder from '@axe-core/playwright'
import type { Locator, Page } from '@playwright/test'
import { test, expect, appReady, expandGroup } from './helpers'

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const PROJECT = 'testview'
const REF = 'journey-testview#2'
const PRIOR = 'journey-testview#1'
const FAILED = 'applies the discount'
const PASSED = 'shows the cart'
const BARE = 'bare check'
const FILES = 'keeps the order history'
const REPORT = `/spaces/general/projects/${PROJECT}/testruns`
const CASES = `/spaces/general/projects/${PROJECT}/testcases`
const AFTER_TABS = ['results', 'metadata', 'defects', 'history', 'matrix', 'retries', 'metrics', 'attachments']

const PAIRS = process.env.TOR_TV_PAIRS ?? ''
const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')

/** one shot, two copies: the test's own output and, under TOR_TV_PAIRS,
 *  the pair's directory with the side's manifest (read back and merged: a
 *  red cell restarts the worker, and the base's cells red) */
async function shot(page: Page, name: string): Promise<void> {
  const bytes = await page.screenshot({ path: test.info().outputPath(`${name}.png`), animations: 'disabled' })
  console.log(`shot ${name}.png: ${bytes.length} bytes, sha256 ${sha256(bytes)}`)
  if (!PAIRS) return
  mkdirSync(PAIRS, { recursive: true })
  writeFileSync(join(PAIRS, `${name}.png`), bytes)
  const file = join(PAIRS, 'manifest.json')
  const manifest = existsSync(file)
    ? (JSON.parse(readFileSync(file, 'utf8')) as { shots: Array<{ name: string; bytes: number; sha256: string }> })
    : { side: process.env.TOR_TV_SIDE ?? '', commit: process.env.TOR_TV_COMMIT ?? '', base: BASE, ref: REF, shots: [] }
  manifest.shots = [...manifest.shots.filter((s) => s.name !== name), { name, bytes: bytes.length, sha256: sha256(bytes) }]
  writeFileSync(file, JSON.stringify(manifest, null, 2) + '\n')
}

interface Seeded {
  run: string
  prior: string
  rid: string
  cartRid: string
  bareRid: string
  priorRid: string
  filesRid: string
  caseId: string
  cartCaseId: string
}

async function seeded(page: Page): Promise<Seeded> {
  const runs = ((await (await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)).json()) as {
    data: { id: string; externalRef?: string }[]
  }).data
  const run = runs.find((r) => r.externalRef === REF)?.id ?? ''
  const prior = runs.find((r) => r.externalRef === PRIOR)?.id ?? ''
  expect(run, `${REF} is seeded`).toBeTruthy()
  const results = async (id: string) =>
    ((await (await page.request.get(`/api/v1/projects/${PROJECT}/testruns/${id}/results?limit=50`)).json()) as {
      data: { id: string; name: string; caseId: string; isLatest: boolean }[]
    }).data
  const now = await results(run)
  const by = (name: string) => now.find((r) => r.name === name && r.isLatest)!
  const then = await results(prior)
  return {
    run,
    prior,
    rid: by(FAILED).id,
    cartRid: by(PASSED).id,
    bareRid: by(BARE).id,
    priorRid: then.find((r) => r.name === FAILED)!.id,
    filesRid: by(FILES).id,
    caseId: by(FAILED).caseId,
    cartCaseId: by(PASSED).caseId,
  }
}

async function theme(page: Page, scheme: 'light' | 'dark'): Promise<void> {
  await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
}

/** the app holds a live event stream, so the network never idles: after
 *  the content assertion, the late reads (counts, islands) get a beat */
const settle = (page: Page): Promise<void> => page.waitForTimeout(800)

const SIZES = [
  { w: 1440, h: 1000 },
  { w: 390, h: 844 },
]

/** open a result by its deep link and wait for the detail's document */
async function openResult(page: Page, run: string, rid: string, query = ''): Promise<void> {
  await page.goto(`${REPORT}/${run}/report/${query}#${rid}`)
  // not appReady: on a phone the linked test's sheet hides the bottom bar;
  // the verdict is in the routed view and says more
  await expect(page.getByTestId('composed-verdict').first()).toBeVisible()
  await settle(page)
}

const tab = (page: Page, key: string) => page.getByTestId(`detail-tab-${key}`).first()
const panel = (page: Page, key: string) => page.getByTestId(`detail-panel-${key}`).first()

/** the whole of what is open, in a window tall enough to hold it */
async function wholeShot(page: Page, name: string, size: { w: number; h: number }): Promise<void> {
  await page.setViewportSize({ width: size.w, height: 2600 })
  await page.waitForTimeout(300)
  await shot(page, name)
  await page.setViewportSize({ width: size.w, height: size.h })
}

async function topOf(page: Page, selector: string): Promise<number> {
  const box = await page.locator(selector).first().boundingBox()
  return box ? Math.round(box.y) : -1
}

test.describe.configure({ mode: 'default' })

/** the body of a rendered markdown text: the preview draws into its own frame */
const rendered = (scope: Locator) => scope.frameLocator('iframe').locator('body')

test.beforeAll(() => {
  execFileSync('bash', [join(ROOT, 'web/tests/journey/seed-journey.sh'), BASE, '--testview'], {
    cwd: ROOT,
    stdio: 'inherit',
  })
})

for (const size of SIZES) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`@pair results-first ${size.w} ${scheme}: the failed test on arrival`, async ({ page, clean }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      await openResult(page, s.run, s.rid)
      await expect(page.getByTestId('composed-steps').first()).toBeVisible()
      await shot(page, `results-first-${size.w}-${scheme}`)
      await wholeShot(page, `results-whole-${size.w}-${scheme}`, size)
      console.log(
        `measured ${size.w}x${size.h}: Test body at ${await topOf(page, '[data-testid="composed-steps"]')}px, ` +
          `the failing step at ${await topOf(page, '[data-testid="composed-steps"] :text("apply the discount")')}px`,
      )

      await expect(tab(page, 'results')).toHaveAttribute('aria-selected', 'true')
      const results = panel(page, 'results')
      await expect(results.getByTestId('composed-steps')).toBeVisible()
      for (const gone of ['result-tags', 'composed-properties', 'composed-links', 'composed-environment', 'result-description']) {
        await expect(results.getByTestId(gone), `${gone} is not on Results`).toHaveCount(0)
      }
      await expect(page.getByTestId('report-lastruns'), 'no strip above the header').toHaveCount(0)
      const order = await results
        .locator('[data-testid="composed-setup"], [data-testid="composed-steps"], [data-testid="composed-teardown"], [data-testid="composed-parameters"]')
        .evaluateAll((els) => els.map((e) => e.getAttribute('data-testid')))
      expect(order).toEqual(['composed-setup', 'composed-steps', 'composed-teardown', 'composed-parameters'])
      expect(new URL(page.url()).searchParams.has('tab')).toBe(false)
      clean('results first')
    })

    test(`@pair metadata-tab ${size.w} ${scheme}: what describes the test`, async ({ page, clean }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      await openResult(page, s.run, s.rid)
      // the base has no Metadata tab: its picture is the top of Summary
      if (await tab(page, 'metadata').count()) {
        await tab(page, 'metadata').click()
        await expect(panel(page, 'metadata').getByTestId('result-description')).toBeVisible()
        await settle(page)
      }
      await page.mouse.move(0, 0)
      await shot(page, `metadata-tab-${size.w}-${scheme}`)
      await wholeShot(page, `metadata-tab-whole-${size.w}-${scheme}`, size)

      await expect(tab(page, 'metadata')).toHaveAttribute('aria-selected', 'true')
      const meta = panel(page, 'metadata')
      const parts = await meta
        .locator('[data-testid="result-tags"], [data-testid="result-description"], [data-testid="composed-properties"], [data-testid="composed-links"], [data-testid="composed-identity"], [data-testid="composed-environment"]')
        .evaluateAll((els) => els.map((e) => e.getAttribute('data-testid')))
      expect(parts).toEqual(['result-tags', 'result-description', 'composed-properties', 'composed-links', 'composed-identity', 'composed-environment'])
      await expect(meta.locator('[data-testid^="result-tag-"]')).toHaveCount(5)
      await expect(meta.getByTestId('composed-properties').locator('.meta-kv')).toHaveCount(14)
      await expect(meta.getByTestId('composed-links').locator('.link-chip')).toHaveCount(3)
      await expect(meta.getByTestId('result-description')).toContainText('From the test case')
      await expect(rendered(meta.getByTestId('result-description'))).toContainText('Last line of the description.')
      await expect(meta).not.toContainText('never-shown')
      clean('metadata tab')
    })

    test(`@pair case-metadata ${size.w} ${scheme}: the test case page, both tabs`, async ({ page, clean }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      await page.goto(`${CASES}/${s.caseId}`)
      await appReady(page)
      await expect(page.getByTestId('case-history')).toBeVisible()
      await settle(page)
      await shot(page, `case-runs-${size.w}-${scheme}`)
      const meta = page.getByTestId('case-tab-metadata')
      if (await meta.count()) {
        await meta.click()
        await expect(page.getByTestId('case-description-card')).toBeVisible()
        await settle(page)
      }
      await page.mouse.move(0, 0)
      await shot(page, `case-metadata-${size.w}-${scheme}`)

      await expect(meta).toHaveAttribute('aria-selected', 'true')
      await expect(page.getByTestId('case-description-card')).toBeVisible()
      const keys = await page.locator('[role="tab"][data-testid^="case-tab-"]').evaluateAll((els) => els.map((e) => e.getAttribute('data-testid')))
      expect(keys.slice(0, 2)).toEqual(['case-tab-runs', 'case-tab-metadata'])
      await page.getByTestId('case-tab-runs').click()
      await expect(page.getByTestId('case-history')).toBeVisible()
      await expect(page.getByTestId('case-description-card'), 'no description above the runs').toHaveCount(0)
      clean('case page')
    })
  }

  test(`@pair history-strip ${size.w} light: the strip stands in History`, async ({ page, clean }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    await openResult(page, s.run, s.rid)
    await tab(page, 'history').click()
    await expect(page.getByTestId('composed-history')).toBeVisible()
    await settle(page)
    await page.mouse.move(0, 0)
    await page.waitForTimeout(300)
    await shot(page, `history-strip-${size.w}-light`)

    await expect(tab(page, 'history')).toHaveAttribute('aria-selected', 'true')
    await expect(panel(page, 'history').getByTestId('report-lastruns')).toBeVisible()
    await expect(page.getByTestId('report-lastruns')).toHaveCount(1)
    clean('history strip')
  })
}

/** a phone's own screen: a coarse pointer, where the 44px floor stands */
for (const scheme of ['light', 'dark'] as const) {
  test(`@pair touch 390 ${scheme}: Results, Metadata and the run's Meta under a finger`, async ({ browser }) => {
    const size = { w: 390, h: 844 }
    const context = await browser.newContext({ viewport: { width: size.w, height: size.h }, hasTouch: true, isMobile: true, baseURL: BASE })
    const page = await context.newPage()
    await theme(page, scheme)
    const s = await seeded(page)
    await openResult(page, s.run, s.rid)
    await shot(page, `results-first-390-touch-${scheme}`)
    await wholeShot(page, `results-whole-390-touch-${scheme}`, size)
    // the base has no Metadata tab: its picture is the top of Summary
    if (await tab(page, 'metadata').count()) {
      await tab(page, 'metadata').click()
      await expect(panel(page, 'metadata').getByTestId('result-description')).toBeVisible()
      await settle(page)
    }
    await shot(page, `metadata-tab-390-touch-${scheme}`)
    await wholeShot(page, `metadata-tab-whole-390-touch-${scheme}`, size)
    // the run view's Meta pane: the same section component in its other host
    const runs = ((await (await page.request.get('/api/v1/projects/demo/testruns?limit=50')).json()) as {
      data: { id: string; externalRef?: string }[]
    }).data
    const withMeta = runs.find((r) => r.externalRef === 'journey-v3h#2')!.id
    await page.goto(`/spaces/general/projects/demo/testruns/${withMeta}/report/`)
    await page.getByTestId('pane-tab-meta').first().click()
    await expect(page.getByTestId('run-meta-body').locator('.meta-head').first()).toBeVisible()
    await settle(page)
    await shot(page, `run-meta-390-touch-${scheme}`)

    await openResult(page, s.run, s.rid, '?tab=metadata')
    await expect(tab(page, 'metadata')).toHaveAttribute('aria-selected', 'true')
    await expect(panel(page, 'metadata').getByTestId('composed-identity')).toBeVisible()
    await context.close()
  })
}

test('@pair tab-keys 1440 light: Right skips a disabled tab', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1440, height: 1000 })
  await theme(page, 'light')
  const s = await seeded(page)
  await openResult(page, s.run, s.rid)
  await expect(tab(page, 'matrix')).toBeDisabled()
  await tab(page, 'history').click()
  await expect(page.getByTestId('composed-history')).toBeVisible()
  await tab(page, 'history').focus()
  await page.keyboard.press('ArrowRight')
  await settle(page)
  await page.mouse.move(0, 0)
  await page.waitForTimeout(300)
  await shot(page, 'tab-keys-1440-light')

  await expect(tab(page, 'retries')).toHaveAttribute('aria-selected', 'true')
  await expect(tab(page, 'retries')).toBeFocused()
  expect(new URL(page.url()).hash, 'the selected test is unmoved').toBe(`#${s.rid}`)
  // End, Home, the wrap: the ends of the enabled tabs
  await page.keyboard.press('End')
  await expect(tab(page, 'attachments')).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('ArrowRight')
  await expect(tab(page, 'results')).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('ArrowLeft')
  await expect(tab(page, 'attachments')).toBeFocused()
  await page.keyboard.press('Home')
  await expect(tab(page, 'results')).toBeFocused()
  expect(new URL(page.url()).hash).toBe(`#${s.rid}`)
  // one tab stop: Tab leaves the strip
  await page.keyboard.press('Tab')
  expect(await page.evaluate(() => !!document.activeElement?.closest('[role="tablist"]'))).toBe(false)
  clean('tab keys')
})

test('a selection drops the tab and keeps the flags; Back restores it (P6)', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1440, height: 1000 })
  const s = await seeded(page)
  await openResult(page, s.run, s.rid, '?nav=0')
  await tab(page, 'history').click()
  await expect(page).toHaveURL(/[?&]tab=history/)
  await expandGroup(page, 'Checkout')
  await expandGroup(page, 'Cart')
  await page.locator(`[data-testid="tree-node-${PASSED}"]`).first().click()
  await expect(page).toHaveURL(new RegExp(`#${s.cartRid}$`))
  await expect(tab(page, 'results')).toHaveAttribute('aria-selected', 'true')
  let url = new URL(page.url())
  expect(url.searchParams.has('tab')).toBe(false)
  expect(url.searchParams.get('nav')).toBe('0')
  await page.goBack()
  await expect(page).toHaveURL(new RegExp(`#${s.rid}$`))
  await expect(tab(page, 'history')).toHaveAttribute('aria-selected', 'true')
  url = new URL(page.url())
  expect(url.searchParams.get('tab')).toBe('history')
  // a History row opens the same test in another run and keeps the tab
  await panel(page, 'history').locator('a.row-link').first().click()
  await expect(page).toHaveURL(new RegExp(`${s.prior}/report.*#${s.priorRid}`))
  await expect(tab(page, 'history')).toHaveAttribute('aria-selected', 'true')
  expect(new URL(page.url()).searchParams.get('tab')).toBe('history')
  clean('selection and tab')
})

test('full size: an attempt link in History keeps the open tab', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1440, height: 1000 })
  const s = await seeded(page)
  await openResult(page, s.run, s.rid, `?tab=history&fs=result:${s.rid}`)
  const dialog = page.getByRole('dialog')
  const earlier = dialog.getByRole('button', { name: /earlier attempts/ })
  await expect(earlier.first()).toBeVisible()
  for (const b of await earlier.all()) await b.click()
  await dialog.locator(`a[title="Open this exact attempt"][href*="${s.run}"]`).first().click()
  await expect(page).not.toHaveURL(new RegExp(`#${s.rid}`))
  await expect(dialog).toBeHidden()
  await expect(tab(page, 'history')).toHaveAttribute('aria-selected', 'true')
  await expect(page).toHaveURL(/[?&]tab=history/)
  clean('full-size attempt link')
})

test('a test without metadata has the tab, with its IDs (P4)', async ({ page, clean }) => {
  const s = await seeded(page)
  await openResult(page, s.run, s.bareRid)
  await expect(tab(page, 'metadata')).toBeEnabled()
  await tab(page, 'metadata').click()
  await expect(panel(page, 'metadata').getByTestId('composed-identity')).toContainText(/RES-[0-9A-Z]{7}/)
  for (const gone of ['result-tags', 'result-description', 'composed-properties', 'composed-links']) {
    await expect(panel(page, 'metadata').getByTestId(gone)).toHaveCount(0)
  }
  clean('bare test')
})

test('a cold description link opens over Metadata and closes onto it', async ({ page, clean }) => {
  const s = await seeded(page)
  await page.goto(`${REPORT}/${s.run}/report/?fs=desc:${s.rid}#${s.rid}`)
  await appReady(page)
  const dialog = page.getByTestId('tor-fullscreen')
  await expect(dialog).toBeVisible()
  await expect(rendered(dialog)).toContainText('Last line of the description.')
  await page.keyboard.press('Escape')
  await expect(dialog).toBeHidden()
  await expect(tab(page, 'metadata')).toHaveAttribute('aria-selected', 'true')
  await expect(panel(page, 'metadata').getByTestId('result-description')).toBeVisible()
  clean('cold description link')
})

test('390: the linked last tab is in view, a long full name wraps, nothing scrolls sideways (P10)', async ({ page, clean }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  const s = await seeded(page)
  const sideways = () => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  await openResult(page, s.run, s.rid, '?tab=attachments')
  await expect(tab(page, 'attachments')).toHaveAttribute('aria-selected', 'true')
  const inStrip = () =>
    tab(page, 'attachments').evaluate((el) => {
      const b = el.getBoundingClientRect()
      const s = el.closest('[role="tablist"]')!.getBoundingClientRect()
      return b.left >= s.left - 1 && b.right <= s.right + 1
    })
  await expect.poll(inStrip).toBe(true)
  expect(await sideways()).toBeLessThanOrEqual(0)
  await tab(page, 'metadata').click()
  const full = panel(page, 'metadata').getByTestId('identity-fullname')
  await expect(full).toBeVisible()
  // the phone sheet's drawer hands `word-break: break-word` down to all it
  // holds, which would wrap the name by itself: the pin is the value's OWN
  // rule, so it holds in a host that hands nothing down
  await page.addStyleTag({ content: '.n-drawer { word-break: normal !important }' })
  const box = (await full.boundingBox())!
  expect(box.x + box.width, 'the name ends inside the viewport').toBeLessThanOrEqual(390)
  expect(box.height, 'the name wraps onto several lines').toBeGreaterThan(30)
  const copy = (await panel(page, 'metadata').getByTestId('identity-fullname-copy').boundingBox())!
  expect(copy.x + copy.width).toBeLessThanOrEqual(390)
  expect(await sideways()).toBeLessThanOrEqual(0)
  clean('phone')
})

test('two details on one page keep their own tabs, with unique ids (P8)', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1440, height: 1000 })
  const s = await seeded(page)
  await page.goto(`/spaces/general/projects/${PROJECT}/compare/history?run=${s.run}&result=${s.rid}&mode=dual&tab=metadata#${s.priorRid}`)
  await appReady(page)
  const left = page.getByTestId('dual-col-base')
  const right = page.getByTestId('dual-col-current')
  await expect(left.getByTestId('detail-tab-results')).toHaveAttribute('aria-selected', 'true')
  await expect(right.getByTestId('detail-tab-results')).toHaveAttribute('aria-selected', 'true')
  await settle(page)
  await right.getByTestId('detail-tab-results').focus()
  await page.keyboard.press('End')
  await expect(right.getByTestId('detail-tab-results')).toHaveAttribute('aria-selected', 'false')
  await expect(left.getByTestId('detail-tab-results')).toHaveAttribute('aria-selected', 'true')
  await left.getByTestId('detail-tab-metadata').click()
  await expect(left.getByTestId('detail-tab-metadata')).toHaveAttribute('aria-selected', 'true')
  await expect(right.getByTestId('detail-tab-metadata')).toHaveAttribute('aria-selected', 'false')
  expect(new URL(page.url()).searchParams.get('tab'), 'the way back keeps its tab').toBe('metadata')
  const dup = await page.evaluate(() => {
    const ids = [...document.querySelectorAll('[data-testid="dual-report"] [id]')].map((e) => e.id)
    const all = [...document.querySelectorAll('[id]')].map((e) => e.id)
    return ids.filter((id) => all.filter((x) => x === id).length > 1)
  })
  expect(dup).toEqual([])
  clean('two details')
})

test('the description is edited on the test case page, on Metadata (P11)', async ({ page, clean }) => {
  const s = await seeded(page)
  await page.goto(`${CASES}/${s.cartCaseId}?tab=metadata`)
  await appReady(page)
  await page.getByTestId('case-description-edit').click()
  await page.getByTestId('case-description-md-write').click()
  await page.getByTestId('case-description-md-input').fill('Written on the Metadata tab.')
  await page.getByTestId('case-description-save').click()
  await expect(page.getByTestId('case-description-pinned')).toBeVisible()
  await expect(page.getByTestId('case-description-card')).toContainText('Written on the Metadata tab.')
  await expect(page).toHaveURL(/[?&]tab=metadata/)
  await expect(page.getByTestId('case-tab-metadata')).toHaveAttribute('aria-selected', 'true')
  await page.getByTestId('case-description-reset').click()
  await page.getByTestId('case-description-reset-confirm-verb').click()
  await expect(page.getByTestId('case-description-pinned')).toHaveCount(0)
  clean('case edit')
})

/** what axe already reads on the build before part A, and no more than
 *  that: the names of the last-runs strip's cells (the strip moved, its
 *  cells are unchanged). The step tree's own debts (a focusable caret
 *  inside a summary) are paid: nothing of it is excused. */
function standing(rule: string, target: string): boolean {
  return rule === 'label-content-name-mismatch' && target.includes('lrs-cell-')
}

for (const size of SIZES) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`axe ${size.w} ${scheme}: Results, Metadata and the case page read zero serious`, async ({ page, clean }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      const serious = async (where: string) => {
        const res = await new AxeBuilder({ page }).analyze()
        const bad = res.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')
        const read: string[] = []
        for (const v of bad) {
          const nodes: string[] = []
          for (const target of v.nodes.map((n) => n.target.join(' '))) {
            if (!standing(v.id, target)) nodes.push(target)
          }
          if (nodes.length) read.push(`${where}: ${v.impact} ${v.id} (${nodes.join(', ')})`)
        }
        console.log(`axe ${size.w} ${scheme} ${where}: ${res.violations.length} violation(s), ${bad.length} serious or critical`)
        return read
      }
      const found: string[] = []
      await openResult(page, s.run, s.rid)
      found.push(...(await serious('results')))
      await tab(page, 'metadata').click()
      await expect(panel(page, 'metadata').getByTestId('result-description')).toBeVisible()
      await settle(page)
      found.push(...(await serious('metadata')))
      await page.goto(`${CASES}/${s.caseId}`)
      await expect(page.getByTestId('case-history')).toBeVisible()
      await settle(page)
      found.push(...(await serious('case runs')))
      await page.getByTestId('case-tab-metadata').click()
      await expect(page.getByTestId('case-description-card')).toBeVisible()
      await settle(page)
      found.push(...(await serious('case metadata')))
      expect(found).toEqual([])
      clean('axe')
    })
  }
}

test('390 touch: the tabs and the Metadata controls take a tap across 44px', async ({ browser }) => {
  const context = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, baseURL: BASE })
  const page = await context.newPage()
  const s = await seeded(page)
  await openResult(page, s.run, s.rid)
  const small: string[] = []
  /** where a tap lands, on every match: sweep out from the centre while the
   *  point still answers the target (or a child of it) */
  const sweep = async (selector: string, count: number) => {
    const found = page.locator(selector).filter({ visible: true })
    await expect(found, `${selector} is there`).toHaveCount(count)
    const boxes = await found.evaluateAll((els) =>
      els.map((el) => {
        el.scrollIntoView({ block: 'center', inline: 'center', behavior: 'instant' })
        const r = el.getBoundingClientRect()
        const x = r.left + r.width / 2
        const y = r.top + r.height / 2
        const hits = (px: number, py: number) => {
          const h = document.elementFromPoint(px, py)
          return !!h && (h === el || el.contains(h))
        }
        const run = (dx: number, dy: number) => {
          let n = 0
          while (n < 80 && hits(x + dx * (n + 1), y + dy * (n + 1))) n++
          return n
        }
        const text = (el.textContent?.trim() || el.getAttribute('aria-label') || '').slice(0, 30)
        return { text, w: run(-1, 0) + run(1, 0) + 1, h: run(0, -1) + run(0, 1) + 1 }
      }),
    )
    for (const box of boxes) {
      console.log(`hit ${selector} "${box.text}": ${box.w} x ${box.h}`)
      if (box.w < 44 || box.h < 44) small.push(`${selector} "${box.text}": ${box.w} x ${box.h}`)
    }
  }
  for (const k of AFTER_TABS.filter((k) => !['matrix', 'metrics'].includes(k))) await sweep(`[data-testid="detail-tab-${k}"]`, 1)
  await sweep('[data-testid="composed-parameters"] .meta-head', 1)
  await sweep('[data-testid="composed-parameters"] .meta-kv-value', 3)

  await tab(page, 'metadata').click()
  await expect(panel(page, 'metadata').getByTestId('result-description')).toBeVisible()
  await settle(page)
  const meta = '[data-testid="detail-panel-metadata"]'
  await sweep(`${meta} .meta-head`, 5)
  await sweep(`${meta} .tag-chip`, 5)
  await sweep(`${meta} a.link-chip`, 3)
  await sweep(`${meta} .meta-kv-value`, 15)
  await sweep(`${meta} [data-testid="identity-fullname-copy"]`, 1)
  await sweep(`${meta} [data-testid="composed-identity"] .tor-eid`, 3)

  // the floor is the target's, never the paint's: a one-line chip is painted
  // as under a mouse, and a label's name keeps to its value's middle
  // the painted element is the one that wears the border
  const painted = await page.locator(`${meta} .tag-chip, ${meta} a.link-chip, ${meta} [data-testid="label-value-owner:ada"]`).evaluateAll((els) =>
    els.map((el) => {
      const paint = [el, ...el.children].find((e) => parseFloat(getComputedStyle(e).borderTopWidth) > 0) ?? el
      return Math.round(paint.getBoundingClientRect().height)
    }),
  )
  const offMiddle = await page.locator(`${meta} .meta-kv`).evaluateAll((rows) =>
    rows.map((row) => {
      const middle = (sel: string) => {
        const range = document.createRange()
        range.selectNodeContents(row.querySelector(sel)!)
        const line = range.getClientRects()[0]!
        return line.top + line.height / 2
      }
      return Math.abs(middle('.meta-kv-text') - middle('.meta-kv-name'))
    }),
  )

  // the failed description's Retry
  await page.route('**/testcases/*/description', (r) =>
    r.fulfill({ status: 503, contentType: 'application/json', body: '{"error":{"code":"x","message":"unavailable"}}' }),
  )
  await openResult(page, s.run, s.rid, '?tab=metadata')
  await sweep('[data-testid="result-description-retry"]', 1)
  expect.soft(small, 'every target takes a tap across 44px').toEqual([])
  expect(painted).toHaveLength(9)
  for (const h of painted) expect.soft(h, 'a painted chip keeps its size').toBeLessThan(32)
  for (const off of offMiddle) expect.soft(off, 'the name and the value share a middle').toBeLessThanOrEqual(2)
  await context.close()
})

// ── openspec improve-test-view-steps-attachments (part B; design §10) ────

interface DocStep {
  stepId?: string
  name: string
  steps?: DocStep[]
  link?: { id: string; name: string }
}

/** the result's document: the step ids and the attachments' hashes */
async function documentOf(page: Page, run: string, rid: string) {
  const doc = (await (await page.request.get(`/api/v1/projects/${PROJECT}/testruns/${run}/results/${rid}/document`)).json()) as {
    steps: DocStep[]
    attachments: { link: { id: string; name: string } }[]
  }
  const all = (steps: DocStep[]): DocStep[] => steps.flatMap((x) => [x, ...all(x.steps ?? [])])
  return {
    stepId: (name: string) => all(doc.steps).find((x) => x.name === name)!.stepId!,
    hash: (name: string) => doc.attachments.find((a) => a.link.name === name)!.link.id,
  }
}

const body = (page: Page) => page.getByTestId('composed-steps').first()
/** a step's row by its own name, never by what it holds */
const stepRow = (page: Page, name: string) =>
  body(page).locator('details.step').filter({ has: page.locator(`:scope > summary > .step-name[title="${name}"]`) }).first()
const chip = (scope: Locator, name: string) =>
  scope.locator('.att').filter({ has: scope.page().locator(`.att-name:text-is("${name}")`) }).first()

async function openStep(page: Page, name: string): Promise<void> {
  const row = stepRow(page, name)
  if (!(await row.evaluate((el) => (el as HTMLDetailsElement).open))) await row.locator(':scope > summary').click()
  await expect(row).toHaveJSProperty('open', true)
}

for (const size of SIZES) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`@stepsPair steps-default ${size.w} ${scheme}: a passed test and the failed one on arrival`, async ({ page, clean }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      await openResult(page, s.run, s.filesRid)
      await expect(body(page)).toBeVisible()
      await shot(page, `steps-default-passed-${size.w}-${scheme}`)
      await wholeShot(page, `steps-default-passed-whole-${size.w}-${scheme}`, size)
      const passedOpen = await body(page).locator('details.step[open]').count()
      const passedCount = await body(page).locator('.steps-head [data-testid="counter"]').textContent()
      await openResult(page, s.run, s.rid)
      await expect(body(page)).toBeVisible()
      await shot(page, `steps-default-failed-${size.w}-${scheme}`)
      await wholeShot(page, `steps-default-failed-whole-${size.w}-${scheme}`, size)

      await expect(tab(page, 'results')).toHaveAttribute('aria-selected', 'true')
      expect(passedOpen, 'a passed test arrives closed').toBe(0)
      // five steps and two attachments of the test's own
      expect(passedCount?.trim()).toBe('7')
      for (const name of ['apply the discount', 'compute the total', 'compare with the price list']) {
        await expect(stepRow(page, name), `${name} leads to the failure`).toHaveJSProperty('open', true)
      }
      await expect(stepRow(page, 'open the cart')).toHaveJSProperty('open', false)
      if (size.w === 390) {
        // the counts and the verbs take no name away from a phone
        const cut = await body(page).locator('details.step > summary > .step-name, .att-name').filter({ visible: true }).evaluateAll((els) =>
          els.filter((el) => ['apply the discount', 'compute the total', 'total.log', 'checkout.png', 'environment.txt'].includes(el.textContent!.trim()))
            .map((el) => [el.textContent!.trim(), el.scrollWidth - el.clientWidth] as const),
        )
        expect(cut.map(([name]) => name).sort()).toEqual(['apply the discount', 'checkout.png', 'compute the total', 'environment.txt', 'total.log'])
        expect(cut.filter(([, over]) => over > 0), 'names cut on a phone').toEqual([])
      }
      clean('steps default')
    })

    test(`@stepsPair attachment-kinds ${size.w} ${scheme}: the image comparison and a failed read`, async ({ page }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      const doc = await documentOf(page, s.run, s.filesRid)
      const log = doc.hash('server.log')
      let fail = true
      await page.route((url) => url.pathname.endsWith(`/attachments/${log}`), async (route) => {
        if (!fail) return route.continue()
        await route.fulfill({ status: 503, contentType: 'application/json', body: '{"error":"unavailable","message":"storage is busy"}' })
      })
      const read: string[] = []
      page.on('request', (r) => {
        if (/\/attachments\/[0-9a-f]{16,}/.test(r.url())) read.push(r.url())
      })
      await openResult(page, s.run, s.filesRid)
      await openStep(page, 'compare the receipts')
      const readBeforeARow = read.length
      const receipts = stepRow(page, 'compare the receipts')
      await chip(receipts, 'receipt.imagediff').locator('.att-main').click()
      await settle(page)
      await chip(receipts, 'receipt.imagediff').scrollIntoViewIfNeeded()
      await page.mouse.move(0, 0)
      await shot(page, `attachment-kinds-imagediff-${size.w}-${scheme}`)
      const serverLog = chip(body(page), 'server.log')
      await serverLog.locator('.att-main').click()
      await settle(page)
      await serverLog.scrollIntoViewIfNeeded()
      await page.mouse.move(0, 0)
      await shot(page, `attachment-kinds-failed-read-${size.w}-${scheme}`)

      expect(readBeforeARow, 'no attachment is read before its row is opened').toBe(0)
      await expect(chip(receipts, 'receipt.imagediff').getByTestId('att-preview-imagediff').locator('img').first()).toBeVisible()
      await expect(serverLog.getByRole('alert')).toContainText('storage is busy')
      // the comparison, the refused read with its Retry and every verb
      const axe = await new AxeBuilder({ page }).include('[data-testid="composed-result-detail"]').analyze()
      const serious = axe.violations
        .filter((v) => v.impact === 'serious' || v.impact === 'critical')
        .flatMap((v) => v.nodes.map((n) => ({ rule: v.id, target: n.target.join(' ') })))
        .filter((n) => !standing(n.rule, n.target))
      expect(serious, 'axe on the result with attachments open').toEqual([])
      fail = false
      await serverLog.getByRole('button', { name: 'Retry' }).click()
      await expect(serverLog).toContainText('GET /orders/1001 200')
    })
  }

  test(`@stepsPair step-link ${size.w} light: the linked step is open and marked`, async ({ page, clean }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    const doc = await documentOf(page, s.run, s.filesRid)
    const id = doc.stepId('load the first page')
    await openResult(page, s.run, s.filesRid, `?step=${id}`)
    await page.mouse.move(0, 0)
    await shot(page, `step-link-${size.w}-light`)

    await expect(tab(page, 'results')).toHaveAttribute('aria-selected', 'true')
    await expect(stepRow(page, 'open the orders')).toHaveJSProperty('open', true)
    const linked = body(page).locator('li.row[data-linked]')
    await expect(linked).toHaveCount(1)
    await expect(linked).toBeInViewport()
    await expect(linked).toContainText('load the first page')
    await expect(stepRow(page, 'compare the receipts'), 'only the way to the step opens').toHaveJSProperty('open', false)
    clean('step link')
  })

  test(`@stepsPair attachment-in-place ${size.w} light: fullscreen from a step, and the page after its close`, async ({ page, clean }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    await openResult(page, s.run, s.rid)
    // open by default after this change; on the base it stands closed
    await openStep(page, 'compare with the price list')
    const total = chip(stepRow(page, 'compare with the price list'), 'total.log')
    await total.scrollIntoViewIfNeeded()
    await total.getByRole('button', { name: 'Open total.log fullscreen' }).click()
    await expect(page).toHaveURL(/[?&]fs=att/)
    await settle(page)
    await shot(page, `attachment-in-place-fullscreen-${size.w}-light`)
    await page.keyboard.press('Escape')
    await expect(page).not.toHaveURL(/[?&]fs=att/)
    await settle(page)
    await page.mouse.move(0, 0)
    await shot(page, `attachment-in-place-closed-${size.w}-light`)

    await expect(tab(page, 'results')).toHaveAttribute('aria-selected', 'true')
    await expect(total).toBeInViewport()
    for (const name of ['apply the discount', 'compute the total', 'compare with the price list']) {
      await expect(stepRow(page, name)).toHaveJSProperty('open', true)
    }
    clean('attachment in place')
  })
}

test('a step link does not follow to another test, and the copy control gives it (P18)', async ({ page, clean, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await page.setViewportSize({ width: 1440, height: 1000 })
  const s = await seeded(page)
  const doc = await documentOf(page, s.run, s.filesRid)
  const id = doc.stepId('sign in')
  await openResult(page, s.run, s.filesRid, '?nav=0')
  const row = body(page).locator('li.row', { has: page.locator('.step-name[title="sign in"]') }).first()
  const copy = row.getByRole('button', { name: 'Copy link to this step' })
  // shown on the row's hover, and on keyboard focus
  await expect(row.locator('.step-link')).toHaveCSS('opacity', '0')
  await copy.focus()
  await expect(row.locator('.step-link')).toHaveCSS('opacity', '1')
  await copy.blur()
  await row.locator('.step-head').hover()
  await expect(row.locator('.step-link')).toHaveCSS('opacity', '1')
  await copy.click()
  const link = new URL(await page.evaluate(() => navigator.clipboard.readText()))
  expect([link.searchParams.get('step'), link.searchParams.get('nav'), link.hash]).toEqual([id, '0', `#${s.filesRid}`])

  // EVERY history write is read: a detail removes a step id its test does
  // not carry, so the settled address alone would not tell who wrote it
  const land = async () => {
    await page.goto(link.pathname + link.search + link.hash)
    await expect(body(page).locator('li.row[data-linked]')).toContainText('sign in')
    await page.evaluate(() => {
      const w = window as unknown as { writes: string[] }
      w.writes = []
      for (const key of ['pushState', 'replaceState'] as const) {
        const write = history[key].bind(history)
        history[key] = (state: unknown, title: string, url?: string | URL | null) => {
          w.writes.push(String(url))
          write(state, title, url)
        }
      }
    })
  }
  const writes = (of: string) => page.evaluate((part) => (window as unknown as { writes: string[] }).writes.filter((u) => u.includes(part)), of)

  await land()
  await expandGroup(page, 'Checkout')
  await expandGroup(page, 'Cart')
  await page.locator(`[data-testid="tree-node-${PASSED}"]`).first().click()
  await expect(page).toHaveURL(new RegExp(`#${s.cartRid}`))
  const toTest = await writes(s.cartRid)
  expect(toTest.length).toBeGreaterThan(0)
  expect.soft(toTest.filter((u) => u.includes('step=')), 'the step stays with its test').toEqual([])
  expect(new URL(page.url()).searchParams.get('nav')).toBe('0')

  // another test run leaves it behind too
  await land()
  await page.getByTestId('run-switcher').first().click()
  // the switcher opens narrowed to this run's ref
  await page.getByTestId('run-switcher-scope').click()
  await page.getByTestId(`run-switcher-opt-${s.prior}`).click()
  await expect(page).toHaveURL(new RegExp(`/testruns/${s.prior}`))
  const toRun = await writes(s.prior)
  expect(toRun.length).toBeGreaterThan(0)
  expect.soft(toRun.filter((u) => u.includes('step=')), 'the step stays with its test run').toEqual([])
  clean('step link')
})

test('@stepsPair attachment-touch 390 light: a row keeps its name beside 44px verbs', async ({ browser }) => {
  const context = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, baseURL: BASE })
  const page = await context.newPage()
  await theme(page, 'light')
  const s = await seeded(page)
  await openResult(page, s.run, s.filesRid)
  for (const name of ['open the orders', 'load the first page', 'export the orders', 'compare the receipts', 'render the invoice']) await openStep(page, name)
  await settle(page)
  await stepRow(page, 'compare the receipts').scrollIntoViewIfNeeded()
  await shot(page, 'attachment-touch-390-light')

  const rows = await body(page).locator('.att-row').filter({ visible: true }).evaluateAll((els) =>
    els.map((el) => {
      const name = el.querySelector('.att-name')!
      const verbs = [...el.querySelectorAll('.att-actions button, .att-open')].map((verb) => {
        verb.scrollIntoView({ block: 'center', behavior: 'instant' })
        const r = verb.getBoundingClientRect()
        const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
        return { w: Math.round(r.width), h: Math.round(r.height), hit: !!hit && (hit === verb || verb.contains(hit) || hit.contains(verb)) }
      })
      return { name: name.textContent, width: Math.round(name.getBoundingClientRect().width), over: el.scrollWidth - el.clientWidth, verbs }
    }),
  )
  console.log(JSON.stringify(rows.map((r) => [r.name, r.width, r.over, r.verbs.length])))
  expect(rows.length).toBeGreaterThanOrEqual(5)
  for (const row of rows) {
    expect.soft(row.width, `${row.name}: the name is readable`).toBeGreaterThanOrEqual(100)
    expect.soft(row.over, `${row.name}: the row holds its content`).toBeLessThanOrEqual(0)
    for (const verb of row.verbs) expect.soft(Math.min(verb.w, verb.h), `${row.name}: a verb takes a tap`).toBeGreaterThanOrEqual(44)
    for (const verb of row.verbs) expect.soft(verb.hit, `${row.name}: nothing covers a verb`).toBe(true)
  }
  await context.close()
})

test('@stepsPair bare-attachment 1440 light: an image, a text and the error', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 1000 })
  await theme(page, 'light')
  const s = await seeded(page)
  const files = await documentOf(page, s.run, s.filesRid)
  const failed = await documentOf(page, s.run, s.rid)
  const at = (hash: string) => `/testruns/${s.run}/attachments/${hash}`
  const open = async (hash: string, name: string) => {
    await page.goto(at(hash))
    await expect(page.locator('.bare-att')).toBeVisible()
    await expect(page.getByText('Loading attachment')).toHaveCount(0)
    await settle(page)
    await shot(page, `bare-attachment-${name}-1440-light`)
  }
  await open(failed.hash('checkout.png'), 'image')
  const images = await page.locator('.bare-att img').count()
  await open(files.hash('server.log'), 'text')
  const text = await page.locator('.bare-att').innerText()
  await open('0'.repeat(64), 'error')

  expect(images, 'the image is shown').toBe(1)
  expect(text).toContain('GET /orders/1001 200')
  await expect(page.locator('.bare-att').getByRole('alert')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Retry' }), 'bytes that are not there offer no retry').toHaveCount(0)
  // the script in the HTML document stays unrun
  await page.goto(at(files.hash('invoice.html')))
  const frame = page.frameLocator('.bare-att iframe')
  await expect(frame.locator('#state')).toHaveText('static document')
})
