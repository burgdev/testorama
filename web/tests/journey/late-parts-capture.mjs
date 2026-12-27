/**
 * THE EVIDENCE PAIR of the late parts (openspec improve-web-performance,
 * tasks 1.3 and 7.5; the pipeline's A18): the same states of the same pages,
 * shot on the base build and on the tip by one recipe, with the pixels that
 * differ counted, and axe on each side. Both servers serve one copy of the
 * same data.
 *
 *   node tests/journey/late-parts-capture.mjs <out> <before> <after>
 *
 * THE STATES AT REST (both sides): a report with a test open, its tag menu,
 * a chart attachment, a description, a Markdown file, the Defects tab, a
 * case's metrics. THE PHONE HEAD (both sides, 390): on arrival with the run's
 * read held, and settled. THE LOADING STATES the change adds (the tip alone,
 * the base has none of them): a part held and a part that could not be
 * fetched.
 *
 * <before> and <after> are the two servers' addresses. The sidebar's build
 * stamp is masked: two builds never share it. The shots and manifest.json
 * land in <out>; TOR_EVIDENCE_BEFORE and TOR_EVIDENCE_AFTER name each side's
 * commit in the manifest.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { chromium } from '@playwright/test'

const [out, before, after] = process.argv.slice(2)
if (!out || !before || !after) {
  console.error('usage: node late-parts-capture.mjs <out> <before> <after>')
  process.exit(2)
}
mkdirSync(out, { recursive: true })

const WIDE = { width: 1440, height: 900 }
const PHONE = { width: 390, height: 844, hasTouch: true, isMobile: true }
/** one clock for both sides, so "an hour ago" reads alike */
const NOW = new Date()

const get = async (path) => {
  const res = await fetch(after + path)
  if (!res.ok) throw new Error(`${path}: ${res.status}`)
  return (await res.json()).data
}
const runOf = async (project, ref) => {
  const run = (await get(`/api/v1/projects/${project}/testruns?limit=200`)).find((r) => r.externalRef === ref)
  if (!run) throw new Error(`${ref} is not seeded`)
  return run.id
}
const resultsOf = (project, run) => get(`/api/v1/projects/${project}/testruns/${run}/results?limit=200`)
const at = (project) => `/spaces/general/projects/${project}`

const rows = await runOf('perf-rows', 'perf-rows#1')
const failed = (await resultsOf('perf-rows', rows)).find((r) => r.status === 'failed')
const charts = await runOf('demo', 'journey-charts#1')
const chartResult = (await resultsOf('demo', charts))[0].id
const view = await runOf('testview', 'journey-testview#2')
const viewResults = await resultsOf('testview', view)
const viewResult = (name) => viewResults.find((r) => r.name === name).id
const v3 = await runOf('demo', 'journey-v3#1')

const reportTest = `${at('perf-rows')}/testruns/${rows}/report#${failed.id}`
const report = `${at('perf-rows')}/testruns/${rows}/report`
const chartTest = `${at('demo')}/testruns/${charts}/report#${chartResult}`
const described = `${at('testview')}/testruns/${view}/report#${viewResult('applies the discount')}`
const exported = `${at('testview')}/testruns/${view}/report#${viewResult('reads the export files')}`
const metrics = `${at('perf-rows')}/testcases/${failed.caseId}?tab=metrics`

const openTags = async (page) => {
  await page.getByTestId('report-tags-btn').click()
}
const openChart = async (page) => {
  await page.getByTestId('detail-tab-attachments').click()
  await page.getByTestId('composed-attachments').locator('[data-testid^="att-chip-"]').first().click()
}
const openNotes = async (page) => {
  await page.getByTestId('detail-tab-attachments').click()
  await page.getByTestId('composed-attachments').locator('[data-testid^="att-chip-"]', { hasText: 'notes.md' }).first().click()
}
const openDescription = async (page) => {
  await page.getByTestId('detail-tab-metadata').click()
}
const openDefects = async (page) => {
  await page.getByTestId('pane-tab-defects').click()
}

/** the states at rest: each from a fresh arrival */
const STATES = [
  { name: 'report-test-open', path: reportTest, ready: '.rp-detail-body [data-testid]' },
  { name: 'tag-menu', path: report, ready: '[data-testid="report-tags-btn"]', reach: openTags, done: '.rp-pop-tag' },
  { name: 'chart-attachment', path: chartTest, ready: '[data-testid="detail-tab-attachments"]', reach: openChart, done: '[data-testid="att-preview-echarts"] canvas', wide: true },
  { name: 'description', path: described, ready: '[data-testid="detail-tab-metadata"]', reach: openDescription, done: '[data-testid="result-description"] iframe', wide: true },
  { name: 'markdown-file', path: exported, ready: '[data-testid="detail-tab-attachments"]', reach: openNotes, done: '[data-testid="att-preview-md"] iframe', wide: true },
  { name: 'defects-tab', path: report, ready: '[data-testid="pane-tab-defects"]', reach: openDefects, done: '[data-testid="run-defects-body"] li' },
  { name: 'case-metrics', path: metrics, ready: '[data-testid="case-metrics-tab"]' },
  { name: 'head-settled', path: report, ready: '[data-testid="run-time-fact"]', phone: true },
  { name: 'head-settled-long-title', path: `${at('demo')}/testruns/${v3}/report`, ready: '[data-testid="run-time-fact"]', phone: true },
]

const sha = (bytes) => createHash('sha256').update(bytes).digest('hex')

/** the pixels that differ between two shots of one size, counted in the browser */
async function differing(page, a, b) {
  return page.evaluate(async ([a, b]) => {
    const load = async (data) => {
      const bitmap = await createImageBitmap(await (await fetch(`data:image/png;base64,${data}`)).blob())
      const canvas = new OffscreenCanvas(bitmap.width, bitmap.height)
      const context = canvas.getContext('2d')
      context.drawImage(bitmap, 0, 0)
      return context.getImageData(0, 0, bitmap.width, bitmap.height)
    }
    const [x, y] = [await load(a), await load(b)]
    if (x.width !== y.width || x.height !== y.height) return -1
    let count = 0
    for (let i = 0; i < x.data.length; i += 4) {
      if (x.data[i] !== y.data[i] || x.data[i + 1] !== y.data[i + 1] || x.data[i + 2] !== y.data[i + 2]) count++
    }
    return count
  }, [a.toString('base64'), b.toString('base64')])
}

const browser = await chromium.launch()
const manifest = {
  recipe: 'web/tests/journey/late-parts-capture.mjs',
  recipeSha256: sha(readFileSync(new URL(import.meta.url))),
  browser: browser.version(),
  clock: NOW.toISOString(),
  before: process.env.TOR_EVIDENCE_BEFORE ?? '',
  after: process.env.TOR_EVIDENCE_AFTER ?? '',
  shots: [],
}
const blank = await (await browser.newContext()).newPage()

async function open(base, { width, height, ...device }, colorScheme) {
  const context = await browser.newContext({ baseURL: base, viewport: { width, height }, colorScheme, reducedMotion: 'reduce', ...device })
  const page = await context.newPage()
  await page.clock.setFixedTime(NOW)
  return { context, page }
}

async function shoot(page, file) {
  await page.mouse.move(0, 0)
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(700)
  const bytes = await page.screenshot({ path: join(out, file), mask: [page.getByTestId('nav-info-text')] })
  return { file, sha256: sha(bytes), bytes }
}

const violations = async (page) =>
  (await new AxeBuilder({ page }).analyze()).violations.map((v) => `${v.id} (${v.impact}): ${v.nodes.length}`)

async function pair(id, sides) {
  const pixels = sides.before.sha256 === sides.after.sha256 ? 0 : await differing(blank, sides.before.bytes, sides.after.bytes)
  delete sides.before.bytes
  delete sides.after.bytes
  manifest.shots.push({ id, pixels, ...sides })
  const axe = sides.before.axe ? `; axe ${JSON.stringify(sides.before.axe)} → ${JSON.stringify(sides.after.axe)}` : ''
  console.log(`${id}: ${pixels} pixels differ${axe}`)
}

for (const size of [WIDE, PHONE]) {
  for (const colorScheme of ['light', 'dark']) {
    for (const state of STATES) {
      if ((state.phone && size === WIDE) || (state.wide && size === PHONE)) continue
      const sides = {}
      for (const [side, base] of [['before', before], ['after', after]]) {
        const { context, page } = await open(base, size, colorScheme)
        await page.goto(state.path)
        await page.locator(state.ready).first().waitFor({ timeout: 90_000 })
        await page.waitForTimeout(2000)
        if (state.reach) await state.reach(page)
        if (state.done) await page.locator(state.done).first().waitFor({ timeout: 60_000 })
        await page.waitForTimeout(1500)
        sides[side] = await shoot(page, `${side}-${state.name}-${size.width}-${colorScheme}.png`)
        sides[side].axe = await violations(page)
        await context.close()
      }
      await pair(`${state.name} ${size.width} ${colorScheme}`, sides)
    }
  }
}

// THE PHONE HEAD ON ARRIVAL: the run's read held until the tabs stand
for (const colorScheme of ['light', 'dark']) {
  for (const [name, path, run] of [
    ['head-arrival', report, rows],
    ['head-arrival-long-title', `${at('demo')}/testruns/${v3}/report`, v3],
  ]) {
    const sides = {}
    for (const [side, base] of [['before', before], ['after', after]]) {
      const { context, page } = await open(base, PHONE, colorScheme)
      let release = () => {}
      const held = new Promise((r) => (release = r))
      await page.route(`**/api/v1/projects/*/testruns/${run}`, async (route) => {
        await held
        await route.continue()
      })
      await page.goto(path)
      await page.locator('.rp-pane-head').waitFor({ timeout: 90_000 })
      await page.waitForTimeout(1500)
      sides[side] = await shoot(page, `${side}-${name}-390-${colorScheme}.png`)
      release()
      await context.close()
    }
    await pair(`${name} 390 ${colorScheme}`, sides)
  }
}

// THE LOADING STATES the change adds, on the tip alone: each part's file (or
// the index) held for the first shot, refused for the second
const PARTS = [
  { name: 'chart', url: /\/assets\/echartsCore-[^/]+\.js$/, path: chartTest, ready: '[data-testid="detail-tab-attachments"]', reach: openChart, box: '[data-testid="att-preview-echarts"]' },
  { name: 'description', url: /\/assets\/MarkdownText-[^/]+\.js$/, path: described, ready: '[data-testid="detail-tab-metadata"]', reach: openDescription, box: '[data-testid="result-description"]' },
  { name: 'defects', url: /\/assets\/RegistryLane-[^/]+\.js$/, path: report, ready: '[data-testid="pane-tab-defects"]', reach: openDefects, box: '[data-testid="run-defects-body"]' },
  { name: 'metrics', url: /\/assets\/MetricHistoryPanel-[^/]+\.js$/, path: metrics, ready: '.ctab-open', box: '.ctab-open' },
  { name: 'tag-menu', url: /search-index\.json/, path: report, ready: '[data-testid="report-tags-btn"]', reach: openTags, box: '.rp-pop-tags' },
]
for (const size of [WIDE, PHONE]) {
  for (const colorScheme of ['light', 'dark']) {
    for (const part of PARTS) {
      if (size === PHONE && !['defects', 'metrics', 'tag-menu'].includes(part.name)) continue
      const { context, page } = await open(after, size, colorScheme)
      let answer = () => {}
      const held = new Promise((r) => (answer = r))
      let asked = false
      await page.route(part.url, async (route) => {
        asked = true
        await held
        await route.abort()
      })
      await page.goto(part.path, { waitUntil: 'commit' })
      await page.locator(part.ready).first().waitFor({ timeout: 90_000 })
      await page.waitForTimeout(1500)
      if (part.reach) await part.reach(page)
      await page.locator(part.box).first().waitFor()
      await page.waitForTimeout(800)
      for (const state of ['held', 'failed']) {
        if (state === 'failed') {
          answer()
          await page.getByText(/did not load/).first().waitFor({ timeout: 30_000 })
        }
        const shot = await shoot(page, `after-${part.name}-${state}-${size.width}-${colorScheme}.png`)
        shot.axe = await violations(page)
        delete shot.bytes
        manifest.shots.push({ id: `${part.name} ${state} ${size.width} ${colorScheme}`, asked, after: shot })
        console.log(`${part.name} ${state} ${size.width} ${colorScheme}: shot${asked ? '' : ' (the file was never asked for)'}; axe ${JSON.stringify(shot.axe)}`)
      }
      await context.close()
    }
  }
}

writeFileSync(join(out, 'manifest.json'), JSON.stringify(manifest, null, 1))
await browser.close()
