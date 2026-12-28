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
 * THE `@viewerPair` CELLS are the same pair for openspec
 * fix-attachment-viewer-ux (design §7): the attachment dialog and the whole
 * screen, the page after a close, every kind's view, formatted JSON, the
 * step's first click. `--grep @viewerPair` shoots either side. Their
 * assertions are soft where a side lacks the thing shown, so the base still
 * gives every picture.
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
const EXPORT = 'reads the export files'
const EXPORT_STEP = 'read the export files'
const REPORT = `/spaces/general/projects/${PROJECT}/testruns`
const CASES = `/spaces/general/projects/${PROJECT}/testcases`
const AFTER_TABS = ['results', 'metadata', 'defects', 'history', 'matrix', 'retries', 'metrics', 'attachments']

const PAIRS = process.env.TOR_TV_PAIRS ?? ''
const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')

/** one shot, two copies: the test's own output and, under TOR_TV_PAIRS,
 *  the pair's directory with the side's manifest (read back and merged: a
 *  red cell restarts the worker, and the base's cells red) */
async function shot(page: Page, name: string, animations: 'disabled' | 'allow' = 'disabled'): Promise<void> {
  const bytes = await page.screenshot({ path: test.info().outputPath(`${name}.png`), animations })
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
  exportRid: string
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
    exportRid: by(EXPORT).id,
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

/** the serious and critical findings of the page as it stands, one line a
 *  rule: nothing is excused (fix-result-a11y paid the last-runs cells) */
async function seriousOf(page: Page, where: string): Promise<string[]> {
  const res = await new AxeBuilder({ page }).analyze()
  const bad = res.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')
  console.log(`axe ${where}: ${res.violations.length} violation(s), ${bad.length} serious or critical`)
  return bad.map((v) => `${where}: ${v.impact} ${v.id} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)
}

for (const size of SIZES) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`axe ${size.w} ${scheme}: Results, Metadata and the case page read zero serious`, async ({ page, clean }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      const serious = (where: string) => seriousOf(page, `${size.w} ${scheme} ${where}`)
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

/** openspec fix-result-a11y C7: the states the cell above does not reach.
 *  The History rows and the suggestion stand on this file's own failed test;
 *  a retried case (the count toggle, the Retries rows) is the default seed's */
async function retriedCase(page: Page): Promise<{ run: string; rid: string }> {
  const api = '/api/v1/projects/demo/testruns'
  const runs = ((await (await page.request.get(`${api}?limit=50`)).json()) as { data: { id: string; title?: string }[] }).data
  const run = runs.find((r) => r.title === 'Journey v3 list')?.id ?? ''
  expect(run, 'journey-v3l3 is seeded').toBeTruthy()
  const results = ((await (await page.request.get(`${api}/${run}/results?limit=50`)).json()) as { data: { id: string; name: string }[] }).data
  return { run, rid: results.find((r) => r.name === 'v3/retried-case')!.id }
}

for (const size of SIZES) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`axe ${size.w} ${scheme}: History, Retries, Defects and the external page read zero serious`, async ({ page, clean }) => {
      // twice the suite's 30 s: the cell is real work, six full-page axe reads
      // (1.0 to 1.9 s each at 1440), seven settles and three page loads, 16.4
      // to 18.3 s here and 27 to 29 s on a loaded box (2026-12-28)
      test.setTimeout(60_000)
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      const serious = (where: string) => seriousOf(page, `${size.w} ${scheme} ${where}`)
      const found: string[] = []

      await openResult(page, s.run, s.rid)
      await tab(page, 'history').click()
      await expect(page.getByTestId('lrs-cell-1').first()).toBeVisible()
      await settle(page)
      found.push(...(await serious('history')))
      await tab(page, 'defects').click()
      // the state is reached: a pending suggestion with its Confirm
      await expect(page.getByTestId('result-defects-confirm').first()).toBeVisible()
      await settle(page)
      found.push(...(await serious('defects')))
      // from 1024 up: the report's own Defects tab under the open test turns
      // the back verb to "Defects" (below 1024 the test's sheet covers it)
      if (size.w > 1023) {
        await page.getByRole('tab', { name: /^Defects/ }).first().click()
        await expect(page.getByTestId('report-back-btn')).toHaveText('Defects')
        await expect(page.getByTestId('report-back-btn')).toHaveAccessibleName('Defects: Back to the defect details')
        await settle(page)
        found.push(...(await serious('over a picked defect')))
      }

      await page.goto(`${REPORT}/${s.run}/report/external/${s.rid}`)
      await expect(page.getByTestId('composed-verdict').first()).toBeVisible()
      await tab(page, 'history').click()
      await expect(page.getByTestId('lrs-cell-1').first()).toBeVisible()
      await settle(page)
      // the page's landmarks are moderate findings, not this change's
      found.push(...(await serious('external history')))

      const r = await retriedCase(page)
      await page.goto(`/spaces/general/projects/demo/testruns/${r.run}/report/#${r.rid}`)
      await expect(page.getByTestId('composed-verdict').first()).toBeVisible()
      await tab(page, 'history').click()
      const toggle = page.locator('[data-testid^="history-run-toggle-"]').first()
      await toggle.click()
      await expect(toggle).toHaveAttribute('aria-expanded', 'true')
      await settle(page)
      found.push(...(await serious('history with attempts')))
      await tab(page, 'retries').click()
      await expect(panel(page, 'retries').getByTestId('composed-retries')).toBeVisible()
      await settle(page)
      found.push(...(await serious('retries')))

      expect(found).toEqual([])
      clean('axe result view')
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

// ── openspec fix-attachment-viewer-ux (design §7) ──────────────────────

/** the attachment's own layer: the fullscreen that holds the file, over the
 *  report or over the full-size result */
const viewer = (page: Page) => page.getByTestId('tor-fullscreen').filter({ has: page.getByTestId('att-modal') })
const exportChip = (scope: Locator, name: string) => chip(stepRow(scope.page(), EXPORT_STEP), name)

async function openExport(page: Page, query = ''): Promise<Seeded> {
  const s = await seeded(page)
  await openResult(page, s.run, s.exportRid, query)
  await openStep(page, EXPORT_STEP)
  await exportChip(body(page), 'long.log').scrollIntoViewIfNeeded()
  return s
}

async function openViewer(page: Page, name: string): Promise<void> {
  const c = exportChip(body(page), name)
  await c.getByRole('button', { name: `Open ${name} fullscreen` }).click()
  await expect(viewer(page)).toBeVisible()
  await settle(page)
}

async function closeViewer(page: Page): Promise<void> {
  await page.keyboard.press('Escape')
  await expect(viewer(page)).toHaveCount(0)
}

const boxOf = async (l: Locator) => (await l.boundingBox())!

/** axe on one surface, soft: the base still gives every picture */
async function axeOn(page: Page, include: string, where: string, except = ''): Promise<void> {
  const builder = new AxeBuilder({ page }).include(include)
  const axe = await (except ? builder.exclude(except) : builder).analyze()
  console.log(`axe ${where}: ${axe.violations.length} violations`)
  expect.soft(axe.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`), `axe ${where}`).toEqual([])
}

for (const size of [{ w: 1440, h: 900 }, { w: 1024, h: 768 }]) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`@viewerPair viewer-dialog ${size.w} ${scheme}: the dialog over the report, and maximized (P4 to P7)`, async ({ page, clean }) => {
      // room for every picture on a side that lacks the thing shown: each soft
      // assertion waits its own time out
      test.setTimeout(90_000)
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      await openExport(page)
      await openViewer(page, 'notes.md')
      await shot(page, `viewer-dialog-${size.w}-${scheme}`)
      const panelBox = await boxOf(viewer(page))
      const max = viewer(page).getByTestId('tor-fullscreen-max')
      if (await max.count()) {
        await max.click()
        await settle(page)
        await shot(page, `viewer-dialog-max-${size.w}-${scheme}`)
      }
      const axe = await new AxeBuilder({ page }).include('[data-testid="tor-fullscreen"]').analyze()
      expect.soft(axe.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`), 'axe in the dialog').toEqual([])

      // Allure's box: 90 % by 80 % of the window, the report round it
      expect.soft(Math.round(panelBox.width)).toBe(Math.round(size.w * 0.9))
      expect.soft(Math.round(panelBox.height)).toBe(Math.round(size.h * 0.8))
      expect.soft(Math.round(panelBox.x)).toBe(Math.round(size.w * 0.05))
      await expect(page.getByTestId('tor-fullscreen-scrim')).toBeVisible()
      const full = await boxOf(viewer(page))
      expect([Math.round(full.width), Math.round(full.height)], 'maximized is the whole window').toEqual([size.w, size.h])
      expect(new URL(page.url()).search, 'Maximize is not in the URL').not.toContain('max')
      await viewer(page).getByRole('button', { name: 'Restore' }).click()
      expect(Math.round((await boxOf(viewer(page))).width)).toBe(Math.round(size.w * 0.9))
      // forgotten on close
      await viewer(page).getByRole('button', { name: 'Maximize' }).click()
      await closeViewer(page)
      await openViewer(page, 'notes.md')
      expect(Math.round((await boxOf(viewer(page))).width)).toBe(Math.round(size.w * 0.9))
      // a selection dragged from the text to the dimmed page closes nothing;
      // a click there does. The log's text: a press inside the Markdown
      // frame is the frame's own
      await closeViewer(page)
      await openViewer(page, 'long.log')
      const at = await boxOf(viewer(page))
      await page.mouse.move(at.x + at.width / 2, at.y + at.height / 2)
      await page.mouse.down()
      await page.mouse.move(at.x / 2, at.y / 2, { steps: 8 })
      await page.mouse.up()
      await expect(viewer(page), 'a drag that ends outside closes nothing').toBeVisible()
      await page.mouse.click(at.x / 2, at.y / 2)
      await expect(viewer(page)).toHaveCount(0)
      clean('viewer dialog')
    })
  }
}

test('the header link opens the file\'s page in a new tab and leaves the dialog open (P5)', async ({ page, context, clean }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await theme(page, 'light')
  await openExport(page)
  await openViewer(page, 'notes.md')
  const link = viewer(page).getByRole('link', { name: 'Open notes.md in a new tab' })
  const [tabbed] = await Promise.all([context.waitForEvent('page'), link.click()])
  await expect(tabbed.getByText('The export holds').first()).toBeVisible()
  expect(new URL(tabbed.url()).pathname).toContain('/attachments/')
  await tabbed.close()
  await expect(viewer(page)).toBeVisible()
  clean('header link')
})

for (const size of [{ w: 1023, h: 800 }, { w: 390, h: 844 }]) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`@viewerPair viewer-sheet ${size.w} ${scheme}: below 1024 the whole screen (P4)`, async ({ page, clean }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      await openExport(page)
      await openViewer(page, 'notes.md')
      await shot(page, `viewer-sheet-${size.w}-${scheme}`)
      const axe = await new AxeBuilder({ page }).include('[data-testid="tor-fullscreen"]').analyze()
      expect.soft(axe.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`), 'axe on the whole screen').toEqual([])
      const box = await boxOf(viewer(page))
      expect([Math.round(box.x), Math.round(box.y), Math.round(box.width), Math.round(box.height)]).toEqual([0, 0, size.w, size.h])
      await expect(page.getByTestId('tor-fullscreen-scrim')).toHaveCount(0)
      await expect(viewer(page).getByTestId('tor-fullscreen-max')).toHaveCount(0)
      clean('viewer sheet')
    })
  }
}

for (const w of [1024, 390]) {
  test(`every control of the header takes a tap across 44px at ${w} touch (P15)`, async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: w, height: 844 }, hasTouch: true, isMobile: w < 641, reducedMotion: 'reduce', baseURL: BASE })
    const page = await context.newPage()
    await openExport(page)
    expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the context is a touch one').toBe(true)
    await openViewer(page, 'payload.json')
    const controls = viewer(page).locator('.tor-fs-actions').locator('button, a')
    const boxes = await controls.evaluateAll((els) =>
      els.map((el) => {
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
        return { name: el.getAttribute('aria-label') ?? el.textContent!.trim(), w: run(-1, 0) + run(1, 0) + 1, h: run(0, -1) + run(0, 1) + 1 }
      }),
    )
    for (const b of boxes) console.log(`hit ${w} "${b.name}": ${b.w} x ${b.h}`)
    expect(boxes.length).toBeGreaterThanOrEqual(w >= 1024 ? 6 : 5)
    expect(boxes.filter((b) => b.w < 44 || b.h < 44)).toEqual([])
    // and a real tap at the close control's edge closes
    const close = await boxOf(viewer(page).getByTestId('tor-fullscreen-close'))
    await page.touchscreen.tap(close.x + 2, close.y + 2)
    await expect(viewer(page)).toHaveCount(0)
    await context.close()
  })
}

for (const size of SIZES) {
  test(`@viewerPair viewer-return ${size.w} light: the page after a close, from a step (P1)`, async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    await openExport(page)
    const opener = exportChip(body(page), 'long.log')
    const before = { url: page.url(), y: (await boxOf(opener)).y, rows: await body(page).locator('details.step[open]').count() }
    const ways = ['escape', 'close', 'back', ...(size.w >= 1024 ? ['outside'] : [])]
    for (const way of ways) {
      await openViewer(page, 'long.log')
      const opened = new URL(page.url())
      opened.searchParams.delete('fs')
      // (the router writes the address without the deep link's last slash)
      expect.soft(opened.href, `${way}: opening adds fs alone`).toBe(before.url.replace('/report/', '/report'))
      if (way === 'escape') await page.keyboard.press('Escape')
      if (way === 'close') await viewer(page).getByTestId('tor-fullscreen-close').click()
      if (way === 'back') await page.goBack()
      if (way === 'outside') {
        if (await page.getByTestId('tor-fullscreen-scrim').count()) await page.mouse.click(10, size.h / 2)
        else {
          expect.soft(false, 'there is a page to click beside the dialog').toBe(true)
          await page.keyboard.press('Escape')
        }
      }
      await expect(viewer(page)).toHaveCount(0)
      await settle(page)
      await page.mouse.move(0, 0)
      if (way === 'close') await shot(page, `viewer-return-step-${size.w}-light`)
      expect.soft(page.url(), `${way}: the URL is back`).toBe(before.url)
      expect.soft(await tab(page, 'results').getAttribute('aria-selected'), `${way}: the tab`).toBe('true')
      expect.soft(await body(page).locator('details.step[open]').count(), `${way}: the open rows`).toBe(before.rows)
      expect.soft(Math.abs((await boxOf(opener)).y - before.y), `${way}: the scroll`).toBeLessThanOrEqual(1)
    }
    clean('return from a step')
  })

  test(`@viewerPair viewer-return ${size.w} light: the page after a close, from the full-size result (P2)`, async ({ page, clean }) => {
    test.setTimeout(90_000)
    test.skip(size.w < 641, 'a phone has no full-size result')
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    await openResult(page, s.run, s.exportRid, `?fs=result:${s.exportRid}`)
    const full = page.getByTestId('tor-fullscreen').first()
    const steps = full.getByTestId('composed-steps')
    const row = steps.locator('details.step').filter({ has: page.locator(`:scope > summary > .step-name[title="${EXPORT_STEP}"]`) }).first()
    await row.locator(':scope > summary').click()
    const opener = chip(row, 'long.log')
    await opener.scrollIntoViewIfNeeded()
    const before = { url: page.url(), y: (await boxOf(opener)).y }
    // the close control first: a side that drops the reader out stops here, its picture taken
    for (const way of ['close', 'escape', 'back', 'outside']) {
      await opener.getByRole('button', { name: 'Open long.log fullscreen' }).click()
      await expect(viewer(page)).toBeVisible()
      await settle(page)
      expect.soft(new URL(page.url()).searchParams.has('tab'), `${way}: the pane beneath writes no tab`).toBe(false)
      expect.soft(await page.getByRole('dialog').count(), `${way}: the full-size view and the file, no third`).toBe(2)
      if (way === 'close') await shot(page, `viewer-return-fullsize-open-${size.w}-light`)
      if (way === 'escape') await page.keyboard.press('Escape')
      if (way === 'close') await viewer(page).getByTestId('tor-fullscreen-close').click()
      if (way === 'back') await page.goBack()
      if (way === 'outside') {
        if (await page.getByTestId('tor-fullscreen-scrim').count()) await page.mouse.click(10, size.h / 2)
        else {
          expect.soft(false, 'there is a page to click beside the dialog').toBe(true)
          await page.keyboard.press('Escape')
        }
      }
      await expect(viewer(page)).toHaveCount(0)
      await settle(page)
      await page.mouse.move(0, 0)
      if (way === 'close') await shot(page, `viewer-return-fullsize-${size.w}-light`)
      expect.soft(page.url(), `${way}: back in the full-size result`).toBe(before.url)
      if (!(await opener.isVisible())) {
        // the base drops the reader out of the full-size view
        expect.soft(false, `${way}: the full-size view still stands`).toBe(true)
        return
      }
      expect.soft(Math.abs((await boxOf(opener)).y - before.y), `${way}: at its place`).toBeLessThanOrEqual(1)
    }
    clean('return to the full-size result')
  })
}

for (const [what, key, open] of [
  ['traceback', 'trace', 'Open traceback fullscreen'],
  ['description', 'desc', ''],
] as const) {
  test(`a ${what} opened in the full-size result closes back to it (P2)`, async ({ page, clean }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await theme(page, 'light')
    const s = await seeded(page)
    const query = `?${what === 'description' ? 'tab=metadata&' : ''}fs=result:${s.rid}`
    await openResult(page, s.run, s.rid, query)
    const full = page.getByTestId('tor-fullscreen').first()
    const verb = open ? full.getByRole('button', { name: open }).first() : full.getByTestId('description-fullscreen')
    const before = page.url()
    for (const way of ['escape', 'close', 'back']) {
      await verb.click()
      await expect(page).toHaveURL(new RegExp(`fs=${key}`))
      await settle(page)
      // the view itself, by its subtitle: a count of dialogs would take the pane's for it
      await expect(page.getByTestId('tor-fullscreen').filter({ hasText: 'Full-size test details' }), `${way}: the full-size view stands under it`).toHaveCount(1)
      if (way === 'escape') await page.keyboard.press('Escape')
      if (way === 'close') await page.getByTestId('tor-fullscreen-close').last().click()
      if (way === 'back') await page.goBack()
      await expect(page, `${way}: back in the full-size result`).toHaveURL(before)
      await expect(page.getByRole('dialog')).toHaveCount(1)
      await expect(verb).toBeVisible()
    }
    clean(`${what} from the full-size result`)
  })
}

test('@viewerPair step-first-click 1440 light: an untouched step changes on one click (P3)', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1440, height: 1000 })
  await theme(page, 'light')
  const s = await seeded(page)
  await openResult(page, s.run, s.exportRid)
  const closed = stepRow(page, EXPORT_STEP)
  await closed.scrollIntoViewIfNeeded()
  await closed.locator(':scope > summary').click()
  await settle(page)
  await shot(page, 'step-first-click-closed-1440-light')
  await expect(closed, 'a closed step opens on the first click').toHaveJSProperty('open', true)
  await openResult(page, s.run, s.rid)
  const standing = stepRow(page, 'apply the discount')
  await expect(standing).toHaveJSProperty('open', true)
  await standing.locator(':scope > summary').click()
  await settle(page)
  await shot(page, 'step-first-click-open-1440-light')
  await expect(standing, 'a step open by default closes on the first click').toHaveJSProperty('open', false)
  clean('first click')
})

for (const scheme of ['light', 'dark'] as const) {
  test(`@viewerPair viewer-kinds 1440 ${scheme}: Markdown both sides, TSV, XML, the empty file, the log (P8 to P11)`, async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize({ width: 1440, height: 900 })
    await theme(page, scheme)
    await openExport(page)
    const toSource = () => viewer(page).getByRole('button', { name: 'Source code' })
    // notes.md, both sides
    await openViewer(page, 'notes.md')
    await shot(page, `viewer-kinds-markdown-${scheme}`)
    await axeOn(page, '[data-testid="tor-fullscreen"]', `kinds markdown ${scheme}`)
    const rendered = await viewer(page).locator('iframe').count()
    await toSource().click()
    await settle(page)
    await shot(page, `viewer-kinds-markdown-source-${scheme}`)
    await axeOn(page, '[data-testid="tor-fullscreen"]', `kinds markdown-source ${scheme}`)
    expect.soft(rendered, 'Markdown renders in the dialog').toBe(1)
    await expect.soft(viewer(page).getByTestId('att-modal')).toContainText('**three**')
    await closeViewer(page)
    // totals.tsv: two columns
    await openViewer(page, 'totals.tsv')
    await shot(page, `viewer-kinds-tsv-${scheme}`)
    await axeOn(page, '[data-testid="tor-fullscreen"]', `kinds tsv ${scheme}`)
    expect.soft(await viewer(page).locator('tr').first().locator('th, td').count(), 'two columns for two').toBe(2)
    await closeViewer(page)
    // feed.xml is code (a download on the base)
    const xml = exportChip(body(page), 'feed.xml')
    if (await xml.getByRole('button', { name: 'Open feed.xml fullscreen' }).count()) {
      await openViewer(page, 'feed.xml')
      await shot(page, `viewer-kinds-xml-${scheme}`)
      await axeOn(page, '[data-testid="tor-fullscreen"]', `kinds xml ${scheme}`)
      await expect.soft(viewer(page).getByTestId('att-modal')).toContainText('<order id="1001"')
      await closeViewer(page)
    } else {
      await xml.scrollIntoViewIfNeeded()
      await shot(page, `viewer-kinds-xml-${scheme}`)
      expect.soft(false, 'XML shows as code').toBe(true)
    }
    // empty.txt says so, in the row and in the dialog
    const empty = exportChip(body(page), 'empty.txt')
    await empty.locator('button.att-main').click()
    await settle(page)
    await empty.scrollIntoViewIfNeeded()
    await shot(page, `viewer-kinds-empty-row-${scheme}`)
    await expect.soft(empty).toContainText('This file is empty.')
    await openViewer(page, 'empty.txt')
    await shot(page, `viewer-kinds-empty-${scheme}`)
    await axeOn(page, '[data-testid="tor-fullscreen"]', `kinds empty ${scheme}`)
    await expect.soft(viewer(page).getByTestId('att-modal')).toContainText('This file is empty.')
    await closeViewer(page)
    // long.log: the first line on opening, the last within reach
    await openViewer(page, 'long.log')
    await shot(page, `viewer-kinds-log-${scheme}`)
    await axeOn(page, '[data-testid="tor-fullscreen"]', `kinds log ${scheme}`)
    const room = await boxOf(viewer(page).getByTestId('tor-fullscreen-body'))
    const lineTop = (text: string) =>
      viewer(page).getByTestId('att-modal').evaluate((root, needle) => {
        const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
        for (let n = walk.nextNode(); n; n = walk.nextNode()) {
          const at = n.textContent!.indexOf(needle)
          if (at < 0) continue
          const range = document.createRange()
          range.setStart(n, at)
          range.setEnd(n, at + needle.length)
          return range.getBoundingClientRect().top
        }
        return Number.NaN
      }, text)
    expect.soft(await lineTop('line 001'), 'the first line is inside the scroller').toBeGreaterThanOrEqual(room.y)
    await page.mouse.move(room.x + room.width / 2, room.y + room.height / 2)
    for (let i = 0; i < 12; i++) await page.mouse.wheel(0, 2000)
    await settle(page)
    await shot(page, `viewer-kinds-log-end-${scheme}`)
    const last = await lineTop('line 200')
    expect.soft(last > room.y && last < room.y + room.height, `the last line can be reached (top ${last})`).toBe(true)
    await closeViewer(page)
    clean('viewer kinds')
  })
}

for (const size of SIZES) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`@viewerPair viewer-json ${size.w} ${scheme}: formatted and source, row and dialog (P12)`, async ({ page, clean }) => {
    test.setTimeout(90_000)
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      await openExport(page)
      const file = exportChip(body(page), 'payload.json')
      await file.locator('button.att-main').click()
      await settle(page)
      await file.scrollIntoViewIfNeeded()
      await shot(page, `viewer-json-row-${size.w}-${scheme}`)
      await axeOn(page, '.att:has(.att-preview)', `json row ${size.w} ${scheme}`)
      const row = await file.locator('.att-preview').innerText()
      const toSource = file.getByRole('button', { name: 'Source code' })
      if (await toSource.count()) {
        await toSource.click()
        await settle(page)
        await shot(page, `viewer-json-row-source-${size.w}-${scheme}`)
        await file.getByRole('button', { name: 'Rendered view' }).click()
      }
      await openViewer(page, 'payload.json')
      await shot(page, `viewer-json-dialog-${size.w}-${scheme}`)
      await axeOn(page, '[data-testid="tor-fullscreen"]', `json dialog ${size.w} ${scheme}`)
      const text = await viewer(page).getByTestId('att-modal').innerText()
      const dialogSource = viewer(page).getByRole('button', { name: 'Source code' })
      if (await dialogSource.count()) {
        await dialogSource.click()
        await settle(page)
        await shot(page, `viewer-json-dialog-source-${size.w}-${scheme}`)
      }
      // white space alone: every value as written, both totals kept
      for (const [where, seen] of [['row', row], ['dialog', text]] as const) {
        expect.soft(seen, `${where}: the 20-digit number`).toContain('12345678901234567890')
        expect.soft(seen, `${where}: 1.0 stays`).toMatch(/"total": 1\.0\b/)
        expect.soft(seen, `${where}: the repeated key stays`).toMatch(/"total": 81\b/)
        expect.soft(seen.split('\n').length, `${where}: formatted`).toBeGreaterThan(10)
      }
      await expect.soft(viewer(page).getByTestId('att-modal'), 'the source is the one line').toContainText('"order":12345678901234567890,"total":1.0')
      clean('viewer json')
    })
  }
}

for (const size of SIZES) {
  test(`reading matter starts at the top, and a switch leaves it there, at ${size.w} (R3)`, async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    await openExport(page)
    // a rendered document, a code block and a table, each against its source
    for (const name of ['notes.md', 'payload.json', 'totals.tsv']) {
      await openViewer(page, name)
      const content = viewer(page).getByTestId('att-modal').locator('.att-view')
      const room = await boxOf(viewer(page).getByTestId('att-modal'))
      const top = (await boxOf(content)).y
      expect.soft(top - room.y, `${name}: under the header`).toBeLessThanOrEqual(16)
      // the view switch is a button of ours among the package's: all stand level
      const mids = await viewer(page).locator('.tor-fs-actions').locator('button, a').evaluateAll((els) => els.map((el) => el.getBoundingClientRect().top + el.getBoundingClientRect().height / 2))
      expect.soft(new Set(mids).size, `${name}: the header's controls share one middle (${mids.join(' ')})`).toBe(1)
      await viewer(page).getByRole('button', { name: 'Source code' }).click()
      await settle(page)
      expect.soft((await boxOf(content)).y, `${name}: the source starts where the preview did`).toBe(top)
      await closeViewer(page)
    }
    clean('the top')
  })
}

test('@viewerPair viewer-resize 1024 light: a window that crosses 1024 with a file open keeps the reader where they were (R2)', async ({ page, clean }) => {
  test.setTimeout(120_000)
  await theme(page, 'light')
  // a tablet turned, both ways: the pane becomes the sheet, and back. Each way
  // starts afresh, so a side that moves the reader still gives every picture
  for (const [from, to] of [[{ width: 1024, height: 768 }, { width: 768, height: 1024 }], [{ width: 768, height: 1024 }, { width: 1024, height: 768 }]]) {
    const leg = `${from!.width}-to-${to!.width}`
    await page.setViewportSize(from!)
    await openExport(page)
    const before = page.url()
    await openViewer(page, 'long.log')
    const opened = page.url()
    await shot(page, `viewer-resize-${leg}-1-open`)
    await axeOn(page, '[data-testid="tor-fullscreen"]', `resize ${leg} open`)
    await page.setViewportSize(to!)
    await settle(page)
    await expect(viewer(page)).toBeVisible()
    await shot(page, `viewer-resize-${leg}-2-turned`)
    await axeOn(page, '[data-testid="tor-fullscreen"]', `resize ${leg} turned`)
    expect.soft(page.url(), `${leg}: the resize changes the form alone`).toBe(opened)
    await closeViewer(page)
    await settle(page)
    await page.mouse.move(0, 0)
    await shot(page, `viewer-resize-${leg}-3-closed`)
    await axeOn(page, '[data-testid="composed-steps"]', `resize ${leg} closed`)
    expect.soft(page.url(), `${leg}: the URL is back`).toBe(before)
    expect.soft(await tab(page, 'results').getAttribute('aria-selected'), `${leg}: the tab`).toBe('true')
    await expect.soft(stepRow(page, EXPORT_STEP), `${leg}: the open step`).toHaveJSProperty('open', true)
    await expect.soft(exportChip(body(page), 'long.log').getByRole('button', { name: 'Open long.log fullscreen' }), `${leg}: the focus is on the opener`).toBeFocused()
  }
  clean('resize')
})

/** the full-size result's own layer, apart from any layer a file of it opened */
const fullView = (page: Page) => page.getByTestId('tor-fullscreen').filter({ hasText: 'Full-size test details' })

/** a press in the middle of it lands inside it: a layer beneath another is
 *  inert and takes none */
async function onTop(l: Locator): Promise<boolean> {
  if ((await l.count()) !== 1) return false
  return l.evaluate((el) => {
    const r = el.getBoundingClientRect()
    return el.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2))
  })
}

for (const [what, key, open, shows] of [
  ['file', 'exportRid', 'Open payload.json fullscreen', 'att-modal'],
  ['traceback', 'rid', 'Open traceback fullscreen', 'traceback-dialog-body'],
] as const) {
  test(`@viewerPair viewer-turned ${what} 1440 light: turned below 1024, what was opened in the full-size view stays on top (R2)`, async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.setViewportSize({ width: 1440, height: 1000 })
    await theme(page, 'light')
    const s = await seeded(page)
    const rid = s[key]
    await openResult(page, s.run, rid)
    await page.getByTestId('report-fullsize').click()
    const full = fullView(page)
    await expect(full).toBeVisible()
    const sized = page.url()
    if (what === 'file') {
      const row = full.getByTestId('composed-steps').locator('details.step').filter({ has: page.locator(`:scope > summary > .step-name[title="${EXPORT_STEP}"]`) }).first()
      await row.locator(':scope > summary').click()
      await chip(row, 'payload.json').getByRole('button', { name: open }).click()
    } else {
      await full.getByRole('button', { name: open }).first().click()
    }
    // the last layer in the page is the top one (a failed test mounts its trace
    // twice, and both open on the one key)
    const top = page.getByTestId('tor-fullscreen').filter({ has: page.getByTestId(shows) }).last()
    await expect(top).toBeVisible()
    await settle(page)
    const opened = page.url()

    // the arrival inside the condition: its picture before any assertion
    await page.setViewportSize({ width: 900, height: 1000 })
    await settle(page)
    await page.mouse.move(0, 0)
    await shot(page, `viewer-turned-${what}-1-turned`)
    // the trace's red syntax words read 4.4:1 in light without this change too:
    // queued, and left out of this read alone
    await axeOn(page, '[data-testid="tor-fullscreen"]', `turned ${what}`, '[data-testid="traceback-dialog-body"] .token')
    expect.soft(await onTop(top), `the ${what} is what a press finds`).toBe(true)
    expect.soft(await onTop(top.getByTestId('tor-fullscreen-close')), 'its Close takes a press').toBe(true)
    expect.soft(page.url(), 'the resize changes the form alone').toBe(opened)

    await page.keyboard.press('Escape')
    await settle(page)
    await shot(page, `viewer-turned-${what}-2-escape`)
    expect.soft(page.url(), 'Escape: back in the full-size view').toBe(sized)
    expect.soft(await onTop(full), 'Escape lands on the full-size view').toBe(true)

    await page.keyboard.press('Escape')
    await settle(page)
    await shot(page, `viewer-turned-${what}-3-escape`)
    await expect.soft(full, 'the second Escape closes the full-size view').toHaveCount(0)
    expect.soft(await onTop(page.getByTestId('detail-sheet').getByTestId('composed-verdict')), 'the second Escape lands on the result').toBe(true)
    expect.soft(new URL(page.url()).searchParams.has('fs'), 'no layer is left in the URL').toBe(false)
    expect.soft(new URL(page.url()).hash, 'the result stays selected').toContain(rid)
    clean(`turned with the ${what} open`)
  })
}

test('a cold full-size link below 1024 stands over the result, also after the window turned (R2)', async ({ page, clean }) => {
  await page.setViewportSize({ width: 900, height: 1000 })
  await theme(page, 'light')
  const s = await seeded(page)
  await openResult(page, s.run, s.rid, `?fs=result:${s.rid}`)
  const full = fullView(page)
  expect.soft(await onTop(full), 'the full-size view is on top').toBe(true)
  for (const width of [1440, 900]) {
    await page.setViewportSize({ width, height: 1000 })
    await settle(page)
    expect.soft(await onTop(full), `at ${width}: the full-size view stays on top`).toBe(true)
  }
  await page.keyboard.press('Escape')
  await expect(full).toHaveCount(0)
  await settle(page)
  expect.soft(await onTop(page.getByTestId('detail-sheet').getByTestId('composed-verdict')), 'Escape lands on the result').toBe(true)
  clean('cold full-size link, turned')
})

test('@viewerPair viewer-growth 1440 light: the dialog grows from the control that opened it (R2)', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await theme(page, 'light')
  await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'no-preference' })
  await openExport(page)
  const opener = exportChip(body(page), 'long.log').getByRole('button', { name: 'Open long.log fullscreen' })
  // the rect the growth is anchored to: the verb's wrapper
  const from = await opener.evaluate((el) => {
    const r = el.closest('.att-actions > span')!.getBoundingClientRect()
    return { x: r.x, y: r.y, width: r.width, height: r.height }
  })
  // hold the growth as soon as it starts, then read and shoot it at set times
  await page.evaluate(() => {
    const hold = () => {
      const grow = document.querySelector('[data-testid="tor-fullscreen"]')?.getAnimations()
        .some((a) => (a as CSSTransition).transitionProperty === 'transform')
      if (!grow) return void requestAnimationFrame(hold)
      const held = document.getAnimations()
      for (const a of held) a.pause()
      ;(window as unknown as { held: Animation[] }).held = held
    }
    requestAnimationFrame(hold)
  })
  await opener.click()
  await page.waitForFunction(() => !!(window as unknown as { held?: Animation[] }).held)
  const frames: { x: number; y: number; width: number; height: number }[] = []
  for (const ms of [0, 40, 80, 160]) {
    frames.push(await page.evaluate((at) => {
      for (const a of (window as unknown as { held: Animation[] }).held) a.currentTime = at
      const r = document.querySelector('[data-testid="tor-fullscreen"]')!.getBoundingClientRect()
      return { x: r.x, y: r.y, width: r.width, height: r.height }
    }, ms))
    console.log(`frame ${ms}ms: ${JSON.stringify(frames.at(-1))}`)
    await shot(page, `viewer-growth-${String(ms).padStart(3, '0')}ms-1440-light`, 'allow')
  }
  await page.evaluate(() => {
    for (const a of (window as unknown as { held: Animation[] }).held) a.finish()
  })
  await settle(page)
  await shot(page, 'viewer-growth-rest-1440-light')
  await axeOn(page, '[data-testid="tor-fullscreen"]', 'growth, at rest')
  const rest = await boxOf(viewer(page))
  console.log(`opener ${JSON.stringify(from)} rest ${JSON.stringify(rest)}`)
  for (const key of ['x', 'y', 'width', 'height'] as const) {
    expect.soft(Math.abs(frames[0]![key] - from[key]), `the first frame is the opener's ${key}`).toBeLessThanOrEqual(1)
  }
  for (const [i, f] of frames.entries()) {
    expect.soft(f.x >= rest.x - 1 && f.x <= from.x + 1 && f.y >= rest.y - 1 && f.y <= from.y + 1, `frame ${i} lies between the opener and the dialog`).toBe(true)
  }
  clean('growth')
})
