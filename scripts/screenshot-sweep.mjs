/**
 * The fable deep-review evidence sweep (openspec
 * add-fable-deep-review, opus-refined plan): every route ×
 * light/dark × 1440x900/390x844 → .review/screens/ + manifest.json.
 *
 * One capture serves all review blocks; re-runs overwrite the same
 * names so re-shows are comparable. States beyond "populated" land
 * in later evidence iterations (the manifest carries the shape).
 *
 * Usage: node scripts/screenshot-sweep.mjs [base]
 *   base defaults to http://127.0.0.1:8670 (the demo).
 */
import { chromium } from '../web/node_modules/@playwright/test/index.mjs'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const base = process.argv[2] ?? 'http://127.0.0.1:8670'
const outDir = join(process.cwd(), "..", ".review", "screens")
mkdirSync(outDir, { recursive: true })

/** route → view (the manifest's block mapping lives in the plan) */
const ROUTES = [
  { name: 'landing', path: '/' },
  { name: 'space', path: '/spaces/testing' },
  { name: 'dashboards', path: '/spaces/testing/projects/demo/dashboards' },
  { name: 'testruns', path: '/spaces/testing/projects/demo/testruns' },
  { name: 'testcases', path: '/spaces/testing/projects/demo/testcases' },
  { name: 'defects', path: '/spaces/testing/projects/demo/defects' },
  { name: 'milestones', path: '/spaces/testing/projects/demo/milestones' },
  { name: 'storage', path: '/spaces/testing/projects/demo/storage' },
  { name: 'settings', path: '/spaces/testing/projects/demo/settings' },
  { name: 'login', path: '/login' },
  // the core journey: the demo report, its tabs
  { name: 'report-summary', path: '/spaces/testing/projects/demo/testruns/run_01M70YN72Q0T1RJ3DYVJ37NDA4/report' },
  { name: 'report-history', path: '/spaces/testing/projects/demo/testruns/run_01M70YN72Q0T1RJ3DYVJ37NDA4/report?tab=history' },
  { name: 'report-retries', path: '/spaces/testing/projects/demo/testruns/run_01M70YN72Q0T1RJ3DYVJ37NDA4/report?tab=retries' },
  // the big real-world report (the owner's avantgarde data)
  { name: 'ag-report', path: '/spaces/testing/projects/avantgarde-system-integration-test/testruns/run_01M7ABZAFQTFV7WFJDEA044NFR/report' },
  { name: 'ag-testruns', path: '/spaces/testing/projects/avantgarde-system-integration-test/testruns' },
]

const THEMES = ['light', 'dark']
const VPS = [
  { w: 1440, h: 900, tag: 'desktop' },
  { w: 390, h: 844, tag: 'mobile' },
]

const manifest = []
const browser = await chromium.launch()
for (const vp of VPS) {
  for (const theme of THEMES) {
    // one context PER THEME (the init script is per-context; closing
    // inside the loop then re-using it was the crash)
    const ctx = await browser.newContext({ viewport: { width: vp.w, height: vp.h } })
    // the theme key BOTH viewers read (the parity-capture contract)
    await ctx.addInitScript((t) => localStorage.setItem('theme', t), theme)
    const page = await ctx.newPage()
    for (const r of ROUTES) {
      const file = `${r.name}-populated-${theme}-${vp.tag}.png`
      try {
        await page.goto(base + r.path, { waitUntil: 'load', timeout: 30000 })
        await page.waitForTimeout(1800) // charts + SSE settle (load event; networkidle never fires with SSE)
        await page.screenshot({ path: join(outDir, file), fullPage: false })
        manifest.push({ route: r.name, path: r.path, state: 'populated', theme, viewport: vp.tag, file })
        console.log(`sweep: ${file}`)
      } catch (err) {
        manifest.push({ route: r.name, path: r.path, state: 'populated', theme, viewport: vp.tag, file, error: String(err).slice(0, 120) })
        console.log(`sweep: ${file} FAILED: ${String(err).slice(0, 120)}`)
      }
    }
    await ctx.close()
  }
}
await browser.close()
writeFileSync(join(outDir, 'manifest.json'), JSON.stringify(manifest, null, 2))
console.log(`sweep: ${manifest.length} captures → ${outDir}/manifest.json`)
