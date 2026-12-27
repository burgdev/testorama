/**
 * THE EVIDENCE PAIR of the windowed report tree (openspec
 * improve-web-performance, task 1.3; the pipeline's A18): the same states of
 * the same test runs, shot on the base build and on the tip by one recipe,
 * with the pixels that differ counted. Both servers serve one copy of the
 * same data, so a finished run reads the same on both.
 *
 *   node tests/journey/tree-window-capture.mjs <out> <before> <after> <run path>...
 *
 * Two things ride along. axe reads each side's states of the run named
 * `rows…` (the long page of the other takes it minutes), its violations in the
 * manifest. And the live dot, the one pixel the change moves (R5), is shot
 * with motion on, its animation held at two instants; reduced motion, as in
 * every other shot, draws no ring at all.
 *
 * <before> and <after> are the two servers' addresses; each <run path> is a
 * report's address on them, as `name=/path`. The sidebar's build stamp is
 * masked: two builds never share it. The sticky filter cluster gets a layer
 * of its own on both sides: left to the compositor, its text is smoothed by
 * subpixel on one load and in grey on the next, on either side. The shots and manifest.json land
 * in <out>; TOR_EVIDENCE_BEFORE and TOR_EVIDENCE_AFTER name each side's
 * commit in the manifest.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { chromium } from '@playwright/test'

const [out, before, after, ...runs] = process.argv.slice(2)
if (!out || !before || !after || runs.length === 0) {
  console.error('usage: node tree-window-capture.mjs <out> <before> <after> <name=/report/path>...')
  process.exit(2)
}
mkdirSync(out, { recursive: true })

const SIZES = [
  { width: 1440, height: 900 },
  { width: 390, height: 844, hasTouch: true, isMobile: true },
]
/** one clock for both sides, so "an hour ago" reads alike */
const NOW = new Date()

const pane = (page) => page.getByTestId('pane-panel-tests')
const tree = '[data-testid="results-tree"]'

async function rest(page) {
  await page.mouse.move(0, 0)
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(700)
}

/** the tests pane at a part of its way */
async function scrollTo(page, part) {
  await pane(page).evaluate((el, part) => {
    el.scrollTop = Math.round((el.scrollHeight - el.clientHeight) * part)
  }, part)
}

/** a click on the first match that is the topmost thing where it is clicked
 *  (a row under the sticky head is not); false where none is */
async function press(page, selector) {
  const at = await page.evaluate((selector) => {
    for (const el of document.querySelectorAll(selector)) {
      const r = el.getBoundingClientRect()
      const [x, y] = [r.x + Math.min(120, r.width / 2), r.y + Math.min(12, r.height / 2)]
      if (r.width && r.top > 0 && r.top + 14 < innerHeight && el.contains(document.elementFromPoint(x, y))) return [x, y]
    }
    return null
  }, selector)
  if (!at) return false
  await page.mouse.click(at[0], at[1])
  return true
}

/** each state from a fresh arrival; false: this width has no such control */
const STATES = {
  'tree-at-rest': async () => true,
  'tree-middle': async (page) => { await scrollTo(page, 0.5); return true },
  'tree-end': async (page) => { await scrollTo(page, 1); return true },
  'level-opened': async (page) => {
    const closed = `${tree} .trow.branch[aria-expanded="false"]`
    if (await press(page, closed)) return true
    await scrollTo(page, 1)
    await page.waitForTimeout(300)
    return press(page, closed)
  },
  'flat-list': async (page) => press(page, '[data-testid="quick-failures"]'),
  'failed-only': async (page) => press(page, '[data-testid="status-failed"]'),
  'test-open': async (page) => {
    // the middle of the way: rows stand there at both widths
    await scrollTo(page, 0.5)
    await page.waitForTimeout(300)
    return press(page, `${tree} .trow.leaf`)
  },
  'defects-tab': async (page) => press(page, '[role="tab"][data-testid$="defects"], [data-testid="rp-tab-defects"]'),
}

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
  recipe: 'web/tests/journey/tree-window-capture.mjs',
  recipeSha256: sha(readFileSync(new URL(import.meta.url))),
  browser: browser.version(),
  clock: NOW.toISOString(),
  before: process.env.TOR_EVIDENCE_BEFORE ?? '',
  after: process.env.TOR_EVIDENCE_AFTER ?? '',
  shots: [],
}
const blank = await (await browser.newContext()).newPage()

for (const run of runs) {
  const [name, path] = run.split('=')
  for (const { width, height, ...device } of SIZES) {
    for (const colorScheme of ['light', 'dark']) {
      for (const [state, reach] of Object.entries(STATES)) {
        const shot = {}
        for (const [side, base] of [['before', before], ['after', after]]) {
          const context = await browser.newContext({ viewport: { width, height }, colorScheme, reducedMotion: 'reduce', ...device })
          const page = await context.newPage()
          await page.clock.setFixedTime(NOW)
          await page.goto(base + path)
          await page.locator(`${tree} .trow`).first().waitFor({ timeout: 90_000 })
          await page.addStyleTag({ content: '.rp-controls { will-change: transform }' })
          await page.waitForTimeout(2500)
          if (await reach(page)) {
            await rest(page)
            const file = `${side}-${name}-${width}-${colorScheme}-${state}.png`
            const bytes = await page.screenshot({ path: join(out, file), mask: [page.getByTestId('nav-info-text')] })
            shot[side] = { file, sha256: sha(bytes), bytes, rows: await page.locator('.trow').count() }
            if (name.startsWith('rows')) {
              const read = await new AxeBuilder({ page }).analyze()
              shot[side].axe = read.violations.map((v) => `${v.id} (${v.impact}): ${v.nodes.length}`)
            }
          }
          await context.close()
        }
        const id = `${name} ${width} ${colorScheme} ${state}`
        if (!shot.before || !shot.after) {
          console.log(`${id}: not shot (${shot.before ? 'after' : shot.after ? 'before' : 'neither side'} has no such control)`)
          manifest.shots.push({ id, shot: false })
          continue
        }
        const pixels = shot.before.sha256 === shot.after.sha256 ? 0 : await differing(blank, shot.before.bytes, shot.after.bytes)
        delete shot.before.bytes
        delete shot.after.bytes
        manifest.shots.push({ id, pixels, before: shot.before, after: shot.after })
        const axe = shot.before.axe ? `; axe ${JSON.stringify(shot.before.axe)} → ${JSON.stringify(shot.after.axe)}` : ''
        console.log(`${id}: ${pixels} pixels differ; rows ${shot.before.rows} → ${shot.after.rows}${axe}`)
      }
    }
  }
}
// the live dot: a runs list carries it in its head
const list = runs[0].split('=')[1].replace(/\/testruns\/.*$/, '/testruns')
for (const colorScheme of ['light', 'dark']) {
  for (const [side, base] of [['before', before], ['after', after]]) {
    const context = await browser.newContext({ viewport: SIZES[0], colorScheme, deviceScaleFactor: 4 })
    const page = await context.newPage()
    await page.goto(base + list)
    const dot = page.locator('.tor-live-dot').first()
    await dot.waitFor({ timeout: 60_000 })
    await page.waitForTimeout(1500)
    for (const at of [0, 800]) {
      await page.evaluate((at) => {
        for (const a of document.getAnimations()) { a.pause(); a.currentTime = at }
      }, at)
      const box = await dot.boundingBox()
      const file = `${side}-live-dot-${colorScheme}-${at}ms.png`
      const bytes = await page.screenshot({
        path: join(out, file),
        clip: { x: box.x - 14, y: box.y - 14, width: box.width + 28, height: box.height + 28 },
      })
      manifest.shots.push({ id: `live dot ${colorScheme} at ${at} ms, ${side}`, file, sha256: sha(bytes), motion: true })
    }
    await context.close()
  }
}
writeFileSync(join(out, 'manifest.json'), JSON.stringify(manifest, null, 1))
await browser.close()
