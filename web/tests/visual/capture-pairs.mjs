/**
 * The S1b before/after EVIDENCE pairs (add-design-system task 1b.9 —
 * review evidence for the opus UX review, deliberately NOT the
 * regression gate: §8.4 keeps that job on the ad-hoc capture scripts
 * and toHaveScreenshot).
 *
 * Captures the six key views × both themes — plus the report
 * ours-vs-awesome pair on the same seeded run — with the SAME
 * determinism recipe as the visual suite (frozen clock, reduced
 * motion, 1440×900, the bundled fonts), into
 *   _work/design-pairs/s1b/<phase>/   (phase = the argv label)
 *
 * The S1b flow: run with `before` against the pre-S1b server (the
 * running journey server built from the last dist), land the slice,
 * rebuild the dist + restart the server, run with `after` — the two
 * trees diff to the slice's visual delta.
 *
 * Usage (the journey server must be up and seeded):
 *   node tests/visual/capture-pairs.mjs before|after [runRef]
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const phase = process.argv[2]
if (phase !== 'before' && phase !== 'after') {
  console.error('usage: node tests/visual/capture-pairs.mjs before|after [runRef]')
  process.exit(1)
}
const runRef = process.argv[3] ?? 'ci-nightly#1'
const outDir = join(process.cwd(), '..', '_work', 'design-pairs', 's1b', phase)
mkdirSync(outDir, { recursive: true })

async function findRun(ref) {
  const res = await fetch(`${base}/api/v1/projects/demo/testruns?limit=100&show=hidden`)
  const list = (await res.json()).data ?? []
  const run = list.find((r) => r.externalRef === ref)
  if (!run) throw new Error(`run ${ref} not found — seed first (just _journey-serve)`)
  return run.id
}

async function mobileBoardId() {
  const res = await fetch(`${base}/api/v1/projects/mobile/dashboards`)
  const existing = ((await res.json()).data ?? [])[0]?.id
  if (existing) return existing
  // seed the board from the server's last-test-runs template when the
  // journey seed left none (S1b fix round: the pairs must survive a
  // `just journey-clean`; the doc is server-defined — identical every
  // time, and the SAME board serves the before and after phases)
  const templates = await fetch(`${base}/api/v1/projects/mobile/dashboards/templates`).then((r) => r.json())
  const doc = (templates.data ?? []).find((t) => t.key === 'last-test-runs')?.doc
  if (!doc) throw new Error('the last-test-runs template is missing')
  const created = await fetch(`${base}/api/v1/projects/mobile/dashboards`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ name: doc.name, doc }),
  }).then((r) => r.json())
  const id = created?.data?.id ?? created?.id
  if (!id) throw new Error(`board create failed: ${JSON.stringify(created).slice(0, 200)}`)
  return id
}

async function frozenNow() {
  const res = await fetch(`${base}/api/v1/projects/demo/testruns?limit=1`)
  const body = (await res.json()).data ?? []
  const raw = body[0]?.createdAt
  const newest = raw == null ? Date.now() : new Date(raw).getTime()
  return newest + 2 * 60_000
}

/** one capture: name + URL + the content testid that proves the view
 * rendered (the visual suite's helpers logic, mirrored standalone so
 * this script runs under plain node without the Playwright runner) */
async function capture(page, theme, name, path, testid) {
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await page.addInitScript(
    (t) => {
      try {
        localStorage.setItem('testorama.theme', t)
      } catch {
        /* private mode */
      }
    },
    theme,
  )
  await page.goto(`${base}${path}`)
  await page.getByTestId(testid).first().waitFor({ state: 'visible', timeout: 15_000 })
  // NO networkidle: the runs/report surfaces hold a live SSE stream
  // that never idles — settle on the bundled fonts + one paint instead
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(1800)
  const file = join(outDir, `${name}-${theme}.png`)
  await page.screenshot({ path: file })
  console.log(`pair: ${file}`)
}

const runId = await findRun(runRef)
const boardId = await mobileBoardId()
const now = await frozenNow()
const VIEWS = [
  { name: 'projects-overview', path: '/projects', testid: 'project-card-ring' },
  { name: 'runs', path: '/projects/demo/testruns', testid: 'runs-view-cards' },
  { name: 'report-ours', path: `/projects/demo/testruns/${runId}/report`, testid: 'testrun-report' },
  { name: 'defects', path: '/projects/demo/defects', testid: 'defect-list' },
  { name: 'cases', path: '/projects/demo/testcases', testid: 'cases-list' },
  { name: 'board', path: `/projects/mobile/dashboards/${boardId}`, testid: 'board-filter-bar' },
  // the parity oracle on the SAME run: the vendored AWESOME viewer —
  // untouched by S1b (rule 8), so `before` and `after` identical pair
  // partners prove our report moves TOWARD (or with) the oracle
  { name: 'report-awesome', path: `/testruns/${runId}/report/awesome/`, testid: 'tree-leaf' },
]

const browser = await chromium.launch()
try {
  for (const theme of ['light', 'dark']) {
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
    await page.clock.install({ time: new Date(now) })
    for (const v of VIEWS) {
      try {
        await capture(page, theme, v.name, v.path, v.testid)
      } catch (err) {
        // the awesome viewer boots collapsed (no leaf testid visible
        // until expansion) — fall back to its root heading
        if (v.name === 'report-awesome') {
          await page.goto(`${base}${v.path}`)
          await page.waitForLoadState('networkidle')
          await page.waitForTimeout(2500)
          const file = join(outDir, `${v.name}-${theme}.png`)
          await page.screenshot({ path: file })
          console.log(`pair: ${file} (settled boot, no selection)`)
          continue
        }
        throw new Error(`${v.name}/${theme} not proven — ${err.message}`, { cause: err })
      }
    }
    await page.close()
  }
} finally {
  await browser.close()
}
console.log(`pairs: ${phase} complete → ${outDir}`)
