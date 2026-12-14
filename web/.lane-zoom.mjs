/**
 * Zoom probe: one counters cell at high dpr — glyph optical centering
 * evidence for the nudge decision. Usage: node .lane-zoom.mjs [light|dark]
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const base = process.env.TOR_BASE ?? 'http://127.0.0.1:5174'
const theme = process.argv[2] ?? 'light'
const outDir = join(process.cwd(), '..', '.parity', 'run-totals', 'after')
mkdirSync(outDir, { recursive: true })

const list = await (await fetch(`${base}/api/v1/projects/demo/testruns?limit=100`)).json()
const run = list.data.find((r) => r.externalRef === 'ci-nightly#1')
console.log('run counters:', JSON.stringify(run.counters))

const browser = await chromium.launch()
const ctx = await browser.newContext({ viewport: { width: 1440, height: 1000 }, deviceScaleFactor: 4 })
const page = await ctx.newPage()
await page.addInitScript((t) => localStorage.setItem('theme', t), theme)
await page.goto(`${base}/projects/demo/testruns`, { waitUntil: 'networkidle' })
await page.waitForTimeout(600)

// the ci-nightly#1 row's counter cell: total 10 + failed 2 + broken 1 + passed 6 + skipped 1
const cell = page.locator('tr', { hasText: 'ci-nightly#1' }).locator('.counters').first()
await cell.scrollIntoViewIfNeeded()
const box = await cell.boundingBox()
console.log('cell box:', box)
await page.screenshot({
  path: join(outDir, `zoom-chips-${theme}.png`),
  clip: { x: box.x - 8, y: box.y - 6, width: Math.min(box.width + 16, 420), height: box.height + 12 },
})
console.log('zoom captured')
await browser.close()
