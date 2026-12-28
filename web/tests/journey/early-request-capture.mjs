/**
 * THE EVIDENCE PAIR of the early request (openspec improve-web-performance,
 * lot 3; the pipeline's A18). The change asks for a view's files sooner and
 * moves no pixel, so the proof is a pixel-identical pair: every measured
 * view and the report of the largest run, settled, shot on the base build
 * and on the tip by one recipe. Both servers serve one copy of the same
 * data.
 *
 *   node tests/journey/early-request-capture.mjs <out> <before> <after>
 *
 * <before> and <after> are the two servers' addresses. The sidebar's build
 * stamp is masked: two builds never share it. The shots and manifest.json
 * land in <out>; TOR_EVIDENCE_BEFORE and TOR_EVIDENCE_AFTER name each side's
 * commit in the manifest, and before.log and after.log list each side's
 * commit and every shot's sha256. It exits 1 when a pair differs.
 *
 * A settled page is not the same to the pixel on every visit (one build shot
 * against itself differs on some pairs, by anti-aliasing mostly), so a pair
 * that differs is shot again, both sides, up to TAKES times; `take` in the
 * manifest is the take the pair was read on.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { chromium } from '@playwright/test'
import { VIEWS, read, seedWorld } from './perfViews.ts'

const [out, before, after] = process.argv.slice(2)
if (!out || !before || !after) {
  console.error('usage: node early-request-capture.mjs <out> <before> <after>')
  process.exit(2)
}
mkdirSync(out, { recursive: true })

const SIZES = [
  { width: 1440, height: 900 },
  { width: 390, height: 844, hasTouch: true, isMobile: true },
]
/** one clock for both sides, so "an hour ago" reads alike */
const NOW = new Date()
const TAKES = 4
const sha = (bytes) => createHash('sha256').update(bytes).digest('hex')

const world = await seedWorld(after)
const huge = (await read(after, '/api/v1/projects/examples-huge/testruns?limit=1').catch(() => []))[0]?.id
const states = [
  ...VIEWS.map((v) => ({ name: v.name, path: v.path(world), ready: v.ready })),
  ...(huge
    ? [
        {
          name: 'Report of the largest run',
          path: `/spaces/general/projects/examples-huge/testruns/${huge}/report`,
          ready: '[data-testid="results-tree"] .trow',
        },
      ]
    : []),
]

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
  recipe: 'web/tests/journey/early-request-capture.mjs',
  recipeSha256: sha(readFileSync(new URL(import.meta.url))),
  browser: browser.version(),
  clock: NOW.toISOString(),
  before: process.env.TOR_EVIDENCE_BEFORE ?? '',
  after: process.env.TOR_EVIDENCE_AFTER ?? '',
  shots: [],
}
const blank = await (await browser.newContext()).newPage()

async function shoot(base, state, { width, height, ...device }, colorScheme, file) {
  const context = await browser.newContext({ baseURL: base, viewport: { width, height }, colorScheme, reducedMotion: 'reduce', ...device })
  try {
    const page = await context.newPage()
    await page.clock.setFixedTime(NOW)
    await page.goto(state.path)
    await page.locator(state.ready).first().waitFor({ timeout: 90_000 })
    await page.waitForTimeout(2500)
    await page.mouse.move(0, 0)
    await page.evaluate(() => document.fonts.ready)
    await page.waitForTimeout(500)
    const bytes = await page.screenshot({ path: join(out, file), mask: [page.getByTestId('nav-info-text')] })
    return { file, sha256: sha(bytes), bytes }
  } finally {
    await context.close()
  }
}

let differs = 0
for (const size of SIZES) {
  for (const colorScheme of ['light', 'dark']) {
    for (const state of states) {
      const id = `${state.name} ${size.width} ${colorScheme}`
      const slug = id.toLowerCase().replaceAll(' ', '-')
      const sides = {}
      let pixels = -1
      let take = 0
      while (take < TAKES && pixels !== 0) {
        take++
        for (const [side, base] of [['before', before], ['after', after]]) {
          sides[side] = await shoot(base, state, size, colorScheme, `${side}-${slug}.png`)
        }
        pixels = sides.before.sha256 === sides.after.sha256 ? 0 : await differing(blank, sides.before.bytes, sides.after.bytes)
      }
      delete sides.before.bytes
      delete sides.after.bytes
      if (pixels !== 0) differs++
      manifest.shots.push({ id, pixels, take, ...sides })
      console.log(`${id}: ${pixels} pixels differ (take ${take})`)
    }
  }
}

writeFileSync(join(out, 'manifest.json'), JSON.stringify(manifest, null, 1))
for (const side of ['before', 'after']) {
  const lines = manifest.shots.map((s) => `${s[side].file} sha256=${s[side].sha256}`)
  writeFileSync(join(out, `${side}.log`), [`${side}: commit ${manifest[side]}`, ...lines, ''].join('\n'))
}
console.log(`${manifest.shots.length} pairs, ${differs} differ`)
await browser.close()
process.exitCode = differs ? 1 : 0
