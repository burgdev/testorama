/**
 * Capture evidence for fix-defects-surfaces (task 5): the defects
 * registry with search + structured filter in use, the Category popup
 * open at both rail tiers (wide 220px rail + narrow 56px mini rail),
 * and the run page's Defects tab scoped to its run.
 *
 * Usage: TOR_JOURNEY_BASE=http://127.0.0.1:8891 node tests/journey/defects-surfaces-capture.mjs
 * Writes _work/shots/fix-defects-surfaces/*.png (relative to the repo
 * root, which is gitignored like the rest of _work/shots/ — the lane
 * evidence home since fix-repo-layout; run it from web/).
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const outDir = join(process.cwd(), '..', '_work', 'shots', 'fix-defects-surfaces')
mkdirSync(outDir, { recursive: true })

/** the space-scoped defects + report URLs */
const DEFECTS = `${base}/spaces/general/projects/demo/defects`

async function json(path) {
  const res = await fetch(`${base}${path}`)
  if (!res.ok) throw new Error(`${path} -> ${res.status}`)
  return res.json()
}

async function main() {
  // ── seed one confirmed defect with an occurrence in ci-nightly#1 ──
  const runs = await json('/api/v1/projects/demo/testruns?limit=50')
  const nightly = runs.data.find((r) => r.externalRef === 'ci-nightly#1')
  if (!nightly) throw new Error('ci-nightly#1 not seeded')
  const queue = await json('/api/v1/projects/demo/triage/queue?limit=25&state=open')
  let defect = null
  // confirm the first open suggestion — but only when the registry has
  // NO defects yet (capture re-runs stay idempotent: the demo DB does
  // not grow a defect per run)
  const existing = await json('/api/v1/projects/demo/defects?limit=1')
  if (!existing.data?.length) {
    for (const s of queue.data) {
      if (!s.resultId) continue
      try {
        const res = await fetch(`${base}/api/v1/projects/demo/triage/queue/${s.id}/confirm`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ note: 'capture seed' }),
        })
        if (res.ok) {
          const body = await res.json()
          defect = body.data?.defect ?? null
          if (defect) break
        }
      } catch { /* not confirmable: try the next */ }
    }
  }
  if (!defect) {
    // a prior capture already confirmed: take the newest defect
    const list = await json('/api/v1/projects/demo/defects?limit=1')
    defect = list.data[0]
  }
  console.log('capture defect:', defect?.id, defect?.title?.slice(0, 50))
  // the defect's run (its first occurrence) — the filter's target
  const detail = await json(`/api/v1/projects/demo/defects/${defect.id}`)
  const runId = detail.data?.occurrences?.[0]?.testrunId ?? nightly.id

  const browser = await chromium.launch()
  const shot = async (page, name) => {
    await page.waitForTimeout(450)
    await page.screenshot({ path: join(outDir, `${name}.png`) })
    console.log('captured', name)
  }

  // ── WIDE tier (1280px: the 220px rail) ─────────────────────────────
  const wide = await browser.newContext({ viewport: { width: 1280, height: 860 } })
  const wp = await wide.newPage()
  await wp.goto(DEFECTS, { waitUntil: 'networkidle' })

  // 1. the registry: search + structured filter beside it
  await shot(wp, '1-registry-wide-both-bars')

  // 2. the filter in use: the testrun dimension (only this run's defects).
  //    The bar is FOCUSED first — at rest a long run-id token collapses
  //    behind the +N counter (the one-line law); the editing overlay is
  //    the state a triager working the filter actually sees
  await wp.goto(`${DEFECTS}?filter=${encodeURIComponent(`testrun==${runId}`)}`, { waitUntil: 'networkidle' })
  await wp.click('[data-testid="filter-input"]')
  await shot(wp, '2-registry-wide-filter-testrun')
  await wp.keyboard.press('Escape')

  // 3. the Category popup OPEN over the rail (the owner's report)
  await wp.goto(DEFECTS, { waitUntil: 'networkidle' })
  await wp.click('[data-testid="registry-category"]')
  await shot(wp, '3-registry-wide-category-popup')

  // 4. the run page's Defects tab (this run's defects only)
  await wp.goto(`${base}/spaces/general/projects/demo/testruns/${runId}/report`, { waitUntil: 'networkidle' })
  await wp.click('[data-testid="pane-tab-defects"]')
  await shot(wp, '4-run-defects-tab-wide')

  // ── NARROW tier (900px: the 56px mini rail) ────────────────────────
  const narrow = await browser.newContext({ viewport: { width: 900, height: 800 } })
  const np = await narrow.newPage()
  await np.goto(DEFECTS, { waitUntil: 'networkidle' })
  await np.click('[data-testid="registry-category"]')
  await shot(np, '5-registry-narrow-category-popup')

  // ── COMPACT tier (600px: the bottom bar, no left rail) ─────────────
  const compact = await browser.newContext({ viewport: { width: 600, height: 840 } })
  const cp = await compact.newPage()
  await cp.goto(DEFECTS, { waitUntil: 'networkidle' })
  await cp.click('[data-testid="registry-category"]')
  await shot(cp, '6-registry-compact-category-popup')

  await browser.close()
  console.log('evidence dir:', outDir)
}

main().catch((err) => {
  console.error(err)
  process.exit(1)
})
