/**
 * The letters→icons screenshot pairs (openspec add-web-scale task 5,
 * the allure-parity skill's pair law): the status quick-filter row and
 * the test-run steps at the COMPACT tier (≤640 — where the mobile
 * report pass's letter glyphs lived), before vs after the icon ruling.
 *
 *   before: BASE=http://127.0.0.1:8670  (the owner's demo server — the
 *            pre-change embedded build, the real examples-huge data)
 *   after:  BASE=http://127.0.0.1:8891  (the journey server — this
 *            lane's build, the seeded examples-huge)
 *
 * Pairs land in .parity/ (gitignored — review-time evidence only, the
 * durable record is the lane report; the skill's law).
 *
 * Usage (from web/):
 *   node tests/journey/scale-pairs-capture.mjs <base-url> <label>
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.argv[2] ?? 'http://127.0.0.1:8891'
const LABEL = process.argv[3] ?? 'after'
const OUT = join(import.meta.dirname, '..', '..', '..', '.parity', `scale-${LABEL}`)
mkdirSync(OUT, { recursive: true })

/** one run with failures (steps with failed/broken statuses render) */
async function failingRunId(page) {
  const res = await page.request.get(`${BASE}/api/v1/projects/examples-huge/testruns?limit=10`)
  const body = await res.json()
  const run = (body.data ?? []).find((r) => (r.counters?.failed ?? 0) > 0 && (r.counters?.broken ?? 0) > 0)
  if (!run) throw new Error('no failing run found on examples-huge')
  return run.id
}

const browser = await chromium.launch()
const page = await browser.newPage({ viewport: { width: 390, height: 844 } })

// 1. the case view's status quick-filter row at compact (the letters → icons)
await page.goto(`${BASE}/projects/examples-huge/testcases`, { waitUntil: 'load' })
await page.locator('.rp-statusrow').waitFor({ timeout: 60_000 })
await page.waitForTimeout(800) // the counts row settles
const statusrow = page.locator('.rp-statusrow')
await statusrow.screenshot({ path: join(OUT, `case-statusrow-${LABEL}.png`) })

// 2. a failing run's steps at compact (the step glyph law)
const runId = await failingRunId(page)
await page.goto(`${BASE}/projects/examples-huge/testruns/${runId}/report`, { waitUntil: 'load' })
// select the first FAILING result: the tree's initial expansion is
// first-failure, so a failed leaf sits among the first visible rows
// (group rows carry no status icon — :has() picks a real result)
await page.locator('[data-testid="report-browser"]').waitFor({ timeout: 60_000 })
const node = page.locator('[data-testid^="tree-node-"]:has([data-testid="tree-leaf-status-failed"])').first()
await node.click({ timeout: 60_000 })
await page.locator('[data-testid="step-branch"], [data-testid="step-leaf"]').first().waitFor({ timeout: 30_000 })
await page.waitForTimeout(600)
const steps = page.locator('[data-testid="step-branch"], [data-testid="step-leaf"]').first()
await steps.screenshot({ path: join(OUT, `run-steps-${LABEL}.png`) })

// 3. the case list at compact (the windowed render's row anatomy — unchanged)
await page.goto(`${BASE}/projects/examples-huge/testcases`, { waitUntil: 'load' })
await page.locator('[data-testid="cases-list"]').waitFor({ timeout: 60_000 })
await page.waitForTimeout(600)
await page.locator('[data-testid="cases-list"]').screenshot({ path: join(OUT, `case-list-${LABEL}.png`) })

console.log(`pairs captured → ${OUT}`)
await browser.close()
