/**
 * The zai round's visual evidence builder (fix-report-overview gates),
 * corrected by the retro review's fix 6:
 *   - THE THEME BUG: the landed version set the bare localStorage
 *     'theme' key — but that key is only a MIRROR the app WRITES; the
 *     boot reads the PREFS BUCKET (stores/prefs.ts: owner pointer +
 *     `testorama.prefs.v1:<owner>`), so every "dark" capture booted
 *     light (the luma check: 241 vs 241) and three shots shared one
 *     md5. Now the bucket is seeded BEFORE the page boots, the context
 *     also prefers dark (the 'system' fallback resolves dark too), the
 *     capture VERIFIES html[data-theme] before shooting, and the
 *     light/dark pair must differ byte-for-byte or the script fails.
 *   - THE BASE: defaults to the demo server's EMBEDDED prod UI
 *     (just demo restart) — not the vite dev server — so the shots and
 *     the timing proof see the artifact users get.
 *   - The reload-timing block moved to evidence-zai-timing.mjs (which
 *     owns reload-timing.json and its target-measure statement).
 */
import { chromium } from '@playwright/test'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.env.ZAI_BASE ?? 'http://127.0.0.1:8670'
const RUN = process.env.ZAI_RUN ?? 'run_01M8214YK81J2HNC4KRTRJBG94'
const OUT = join(import.meta.dirname, '..', '..', 'openspec', 'changes', 'archive',
  '2026-11-22-fix-report-overview', 'evidence', 'zai')
mkdirSync(OUT, { recursive: true })

const browser = await chromium.launch()

/** seed the prefs bucket the boot actually reads + verify the render */
async function shot(name, width, height, theme, fn) {
  const ctx = await browser.newContext({
    viewport: { width, height },
    // the 'system' fallback resolves dark even if the pref were lost
    colorScheme: theme === 'dark' ? 'dark' : 'light',
  })
  const page = await ctx.newPage()
  await page.addInitScript((t) => {
    const bucket = JSON.stringify({ v: 1, values: { theme: t }, pending: {} })
    try {
      localStorage.setItem('testorama.prefs.v1.owner', 'local')
      localStorage.setItem('testorama.prefs.v1:local', bucket)
      localStorage.setItem('testorama.prefs.v1:device', bucket)
    } catch {
      /* storage blocked — the waitForFunction below fails loudly */
    }
  }, theme)
  await fn(page)
  // THE DARK VERIFICATION: never capture a theme-labeled frame the app
  // did not actually render (the landed builder's three-way md5 collision)
  await page.waitForFunction(
    (t) => document.documentElement.getAttribute('data-theme') === t,
    theme,
    { timeout: 10_000 },
  )
  await page.screenshot({ path: join(OUT, name), fullPage: false })
  await ctx.close()
  console.log('captured', name, `(data-theme=${theme} verified)`)
}

// the overview landing (desktop; the mobile tier routes to the report)
for (const theme of ['light', 'dark']) {
  await shot(`overview-1440-${theme}.png`, 1440, 900, theme, async (p) => {
    await p.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}`, { waitUntil: 'domcontentloaded' })
    await p.waitForSelector('.ov-summary .tor-status-counts', { timeout: 15_000 })
    await p.waitForTimeout(900) // the draw sweep + the ladder settle
  })
}

// the report: filter cluster + hierarchy row (the order menu), both
// themes — WITH a result selected, so the frame is the report proper
// (tree + filter cluster + result pane), not the overview landing the
// route opens on (that state is the overview shot above; the landed
// evidence's overview/report pairs were byte-identical because both
// captured the unselected landing)
for (const theme of ['light', 'dark']) {
  await shot(`report-1440-${theme}.png`, 1440, 900, theme, async (p) => {
    await p.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}/report`, { waitUntil: 'domcontentloaded' })
    await p.waitForSelector('.rp-statusrow', { timeout: 15_000 })
    await p.waitForSelector('.tree-head-tools .rp-sortbtn', { timeout: 15_000 })
    // expand branches until a leaf is on screen, then select it (the
    // tree opens collapsed at suite level)
    for (let i = 0; i < 6 && !(await p.locator('.trow.leaf').count()); i++) {
      const branch = p.locator('.trow.branch').first()
      if (!(await branch.count())) break
      await branch.click()
      await p.waitForTimeout(400)
    }
    await p.locator('.trow.leaf').first().click()
    await p.waitForSelector('[data-testid="report-lastruns"]', { timeout: 15_000 })
    await p.waitForTimeout(900)
  })
}

// the ladder frames: 390 + 320 (the report owns mobile)
for (const w of [390, 320]) {
  await shot(`report-${w}-light.png`, w, 844, 'light', async (p) => {
    await p.goto(`${BASE}/spaces/general/projects/demo/testruns/${RUN}/report`, { waitUntil: 'domcontentloaded' })
    await p.waitForSelector('.rp-statusrow', { timeout: 15_000 })
    await p.waitForTimeout(900)
    // the status row pinned to the top of the viewport for a clean frame
    await p.evaluate(() => document.querySelector('.rp-statusrow')?.scrollIntoView({ block: 'center' }))
  })
}

// THE PAIR LAW: a light/dark pair that shares bytes is a fake-dark
// capture — fail the evidence build instead of landing it
const pairReport = {}
for (const base of ['overview-1440', 'report-1440']) {
  const l = readFileSync(join(OUT, `${base}-light.png`))
  const d = readFileSync(join(OUT, `${base}-dark.png`))
  if (l.equals(d)) {
    throw new Error(`${base}: light and dark shots are byte-identical (fake dark)`)
  }
  pairReport[base] = { lightBytes: l.length, darkBytes: d.length, differ: true }
}
writeFileSync(join(OUT, 'shot-pairs.json'), JSON.stringify(pairReport, null, 2))
console.log('pair law: both 1440 pairs differ (see shot-pairs.json)')

await browser.close()
console.log('done ->', OUT)
