/**
 * The embedded Allure report's summary ring and failed icon (openspec
 * fix-awesome-summary-donut-and-fail-icon — the pin P7, design §4), on the
 * standalone `/testruns/{id}/report/awesome/` mount, at 1440, in light and in
 * dark.
 *
 *   • THE RING AS PAINTED: the cell asks the browser which slice covers each
 *     half degree in the middle of the band (`isPointInFill`), so it reads the
 *     picture and not the path string. For 2 failed, 1 broken, 5 passed and 1
 *     skipped: broken, skipped, failed and passed clockwise from 12 o'clock,
 *     38.5, 38.5, 77.5 and 195.5 degrees, 10 degrees of gaps, no slice over
 *     another, nothing painted in the hole.
 *   • THE FAILED ICON: the two strokes of the cross compute to the on-status
 *     ink and the disc to the failed fill, on the tree's failed row and on a
 *     failed step in the test's body.
 *
 * THE PAIR (design §5): every picture is shot BEFORE the first assertion, so a
 * red base leaves its pictures. `TOR_AS_SHOTS` names the directory they go to
 * (else the test's output directory), `TOR_AS_COMMIT` the commit the server
 * was built at; each shot logs its sha256. The parity shot is the same page
 * with our stylesheet blocked: the release's own styling over the same
 * strings. Its ring and its cross read as ours do; only the colours differ.
 *
 * THE FIXTURE: journey-awesome-summary#1 in its own project, made by the cell
 * (idempotent by ref): nothing of it touches the clean seed.
 */
import { createHash } from 'node:crypto'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'
import type { Locator, Page } from '@playwright/test'
import { test, expect } from './helpers'

const REF = 'journey-awesome-summary#1'
const PROJECT = 'journey-awesome-summary'
const STEP = 'a step that fails'
const FAILED_WITH_STEP = 'stops_at_a_step'

/** the on-status ink (--tor-status-on-fill), the same in both themes */
const ON_STATUS_INK = 'rgb(248, 251, 250)'

/** the owner's mix */
const RESULTS: [string, 'failed' | 'broken' | 'passed' | 'skipped'][] = [
  [FAILED_WITH_STEP, 'failed'],
  ['fails_outright', 'failed'],
  ['breaks', 'broken'],
  ['passes_one', 'passed'],
  ['passes_two', 'passed'],
  ['passes_three', 'passed'],
  ['passes_four', 'passed'],
  ['passes_five', 'passed'],
  ['is_skipped', 'skipped'],
]

/** what the release paints for the mix, clockwise from 12 o'clock */
const WANT_RING: [string, number][] = [
  ['1 broken', 38.5],
  ['1 skipped', 38.5],
  ['2 failed', 77.5],
  ['5 passed', 195.5],
]

async function runId(page: Page): Promise<string | undefined> {
  const res = await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=5&filter=${encodeURIComponent(`external_ref=='${REF}'`)}`)
  if (!res.ok()) return undefined
  const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
  return body.data?.find((r) => r.externalRef === REF)?.id
}

async function ensureFixture(page: Page): Promise<string> {
  const existing = await runId(page)
  if (existing) return existing
  const base = `/api/v1/projects/${PROJECT}/testruns`
  const created = await page.request.post(base, { data: { external_ref: REF, title: 'Journey summary ring' } })
  expect(created.ok(), `${REF}: the fixture run creates`).toBe(true)
  const createdJson = (await created.json()) as { data?: { id: string }; id?: string }
  const run = createdJson.data?.id ?? createdJson.id
  const now = Date.now()
  for (const [i, [name, status]] of RESULTS.entries()) {
    const start = now + i * 100
    const result = {
      uuid: `journey-ring-${i}-${now}`,
      historyId: `journey-ring-${i}`,
      name,
      fullName: `com.journey.ring.RingTest.${name}`,
      status,
      stage: 'finished',
      start,
      stop: start + 50,
      labels: [{ name: 'suite', value: 'Journey / Ring' }],
      ...(status === 'failed' ? { statusDetails: { message: 'AssertionError: the journey ring fixture fails on purpose' } } : {}),
      ...(name === FAILED_WITH_STEP ? { steps: [{ name: STEP, status: 'failed', stage: 'finished', start, stop: start + 20 }] } : {}),
    }
    const uploaded = await page.request.post(`${base}/${run}/results`, {
      multipart: { result: { name: `journey-ring-${i}-result.json`, mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(result)) } },
    })
    expect(uploaded.ok(), `${REF}: result ${i} uploads`).toBe(true)
  }
  const finished = await page.request.post(`${base}/${run}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), `${REF}: the run finishes`).toBe(true)
  const id = await runId(page)
  expect(id, `${REF}: the fixture run resolves by its ref`).toBeTruthy()
  return id!
}

/** open the mount and wait for the summary's ring and the tree's leaves */
async function openMount(page: Page, run: string): Promise<void> {
  await page.goto(`/testruns/${run}/report/awesome/`)
  await expect(page.locator("article[class*='styles_chart__'] svg path").first(), 'the summary ring renders').toBeVisible({ timeout: 15_000 })
  await expect(page.locator('[data-testid="tree-leaf"], [data-testid="tree-arrow"]').first(), 'the tree boots').toBeVisible()
  const leaf = page.locator('[data-testid="tree-leaf"]')
  for (let round = 0; round < 5 && (await leaf.count()) === 0; round++) {
    for (const arrow of await page.locator('[data-testid="tree-arrow"]').all()) {
      await arrow.click({ timeout: 1_000 }).catch(() => undefined)
    }
    await page.waitForTimeout(300)
  }
  await expect(leaf.first(), 'the tree expands').toBeVisible()
  await page.evaluate(() => document.fonts.ready)
}

type Ring = {
  /** degrees painted per slice, at the middle of the band */
  degrees: Record<string, number>
  /** the slices as they come clockwise from 12 o'clock */
  order: string[]
  gaps: number
  overlap: number
  hole: number
  centre: string
}

/** what the browser PAINTS: which slice covers each half degree of the ring
 *  (radius 45) and of the hole (radius 30) */
async function readRing(page: Page): Promise<Ring> {
  return page.evaluate(() => {
    const article = document.querySelector("article[class*='styles_chart__']")!
    const svg = article.querySelector('svg')!
    const paths = [...svg.querySelectorAll('path')]
    const at = (radius: number, deg: number): string[] => {
      const point = svg.createSVGPoint()
      const rad = ((deg - 90) * Math.PI) / 180
      point.x = radius * Math.cos(rad)
      point.y = radius * Math.sin(rad)
      return paths.filter((p) => p.isPointInFill(point)).map((p) => (p.getAttribute('aria-label') ?? '').replace(/ \(.*/, ''))
    }
    const out = { degrees: {} as Record<string, number>, order: [] as string[], gaps: 0, overlap: 0, hole: 0, centre: '' }
    for (let i = 0; i < 720; i++) {
      const deg = i / 2 + 0.25
      const hits = at(45, deg)
      if (hits.length === 0) out.gaps += 0.5
      if (hits.length > 1) out.overlap += 0.5
      for (const slice of hits) {
        out.degrees[slice] = (out.degrees[slice] ?? 0) + 0.5
        if (out.order[out.order.length - 1] !== slice) out.order.push(slice)
      }
      if (at(30, deg).length > 0) out.hole += 0.5
    }
    out.centre = article.querySelector("[aria-label^='Success rate']")?.textContent?.trim() ?? ''
    return out
  })
}

type Glyph = { strokes: string[]; disc: string; fill: string }

/** a failed status icon's computed paint, and the failed fill it should wear */
async function readGlyph(icon: Locator): Promise<Glyph> {
  return icon.evaluate((el) => {
    const probe = document.createElement('div')
    probe.style.cssText = 'position:absolute;visibility:hidden;background-color:var(--color-status-failed-bg)'
    document.body.appendChild(probe)
    const fill = getComputedStyle(probe).backgroundColor
    probe.remove()
    return {
      strokes: [...el.querySelectorAll("[class*='tree-item-icon-stroke']")].map((s) => getComputedStyle(s).stroke),
      disc: getComputedStyle(el.querySelector("[class*='tree-item-icon-bg']")!).fill,
      fill,
    }
  })
}

const failedRowIcon = (page: Page): Locator =>
  page.locator('[data-testid="tree-leaf"]').filter({ hasText: FAILED_WITH_STEP }).getByTestId('tree-leaf-status-failed')

/** shoot, and log the shot's digest beside the commit it was built at */
async function shot(target: Page | Locator, name: string): Promise<void> {
  const dir = process.env.TOR_AS_SHOTS
  if (dir) mkdirSync(dir, { recursive: true })
  const path = dir ? join(dir, `${name}.png`) : test.info().outputPath(`${name}.png`)
  const bytes = await target.screenshot({ path, animations: 'disabled' })
  const sha = createHash('sha256').update(bytes).digest('hex')
  console.log(`shot ${name}.png at ${process.env.TOR_AS_COMMIT ?? 'unnamed'}: ${bytes.length} bytes, sha256 ${sha}`)
}

for (const theme of ['light', 'dark'] as const) {
  test(`the Awesome summary paints one ring and the failed icon its cross — ${theme}`, async ({ page, context, clean }) => {
    const run = await ensureFixture(page)
    await page.emulateMedia({ colorScheme: theme })
    await openMount(page, run)
    await clean('the mount boots with every fetch answered')
    expect(await page.evaluate(() => document.documentElement.getAttribute('data-theme')), 'the mount follows the scheme').toBe(theme)

    // THE PICTURES AND THE READS first: every assertion comes after them
    const rowIcon = failedRowIcon(page)
    await shot(page, `summary-${theme}`)
    await shot(page.locator("article[class*='styles_chart__']"), `ring-${theme}`)
    await shot(page.locator('[data-testid="tree-leaf"]').filter({ hasText: FAILED_WITH_STEP }), `failed-row-${theme}`)
    const ring = await readRing(page)
    const row = await readGlyph(rowIcon)

    await page.locator('[data-testid="tree-leaf"]').filter({ hasText: FAILED_WITH_STEP }).click()
    const stepHead = page.getByTestId('test-result-step-header').filter({ hasText: STEP })
    await expect(stepHead, 'the failed test opens with its failed step').toBeVisible()
    await shot(stepHead, `failed-step-${theme}`)
    const step = await readGlyph(stepHead.getByTestId('tree-leaf-status-failed'))

    // the parity page: our stylesheet blocked, by a pattern that matches the
    // link with its query
    const parity = await context.newPage()
    let blocked = 0
    await parity.route('**/brand.css*', (route) => {
      blocked++
      return route.abort()
    })
    await parity.emulateMedia({ colorScheme: theme })
    await openMount(parity, run)
    await shot(parity, `parity-summary-${theme}`)
    await shot(parity.locator("article[class*='styles_chart__']"), `parity-ring-${theme}`)
    await shot(parity.locator('[data-testid="tree-leaf"]').filter({ hasText: FAILED_WITH_STEP }), `parity-failed-row-${theme}`)
    const parityRing = await readRing(parity)
    const parityRow = await readGlyph(failedRowIcon(parity))
    await parity.close()

    console.log(`ring ${theme}: ${JSON.stringify(ring)}`)
    console.log(`glyph ${theme}: row ${JSON.stringify(row)} step ${JSON.stringify(step)} release ${JSON.stringify(parityRow)}`)

    // THE RING
    expect.soft(ring.order, 'clockwise from 12 o’clock, smallest first').toEqual(WANT_RING.map(([slice]) => slice))
    for (const [slice, want] of WANT_RING) {
      const got = ring.degrees[slice] ?? 0
      expect.soft(Math.abs(got - want), `${slice} paints ${got} degrees, want ${want}`).toBeLessThanOrEqual(1)
    }
    expect.soft(Math.abs(ring.gaps - 10), `the gaps sum to ${ring.gaps} degrees, want 10`).toBeLessThanOrEqual(1)
    expect.soft(ring.overlap, 'no slice covers another').toBe(0)
    expect.soft(ring.hole, 'nothing is painted inside the hole').toBe(0)
    expect.soft(ring.centre, 'the centre reads the success rate').toBe('62.5%')

    // THE FAILED ICON
    for (const [where, glyph] of [['the failed row', row], ['the failed step', step]] as const) {
      expect.soft(glyph.strokes, `${where}: the cross is two strokes in the on-status ink`).toEqual([ON_STATUS_INK, ON_STATUS_INK])
      expect.soft(glyph.disc, `${where}: the disc is the failed fill`).toBe(glyph.fill)
    }

    // THE PARITY: the release's own styling over the same strings
    expect(blocked, 'our stylesheet was blocked on the parity page').toBeGreaterThan(0)
    expect.soft(parityRing, 'the ring’s geometry is the release’s').toEqual(ring)
    expect.soft(parityRow.strokes.every((s) => s !== 'none'), 'the release draws the cross').toBe(true)
  })
}
