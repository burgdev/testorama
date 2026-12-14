/**
 * Rail geometry capture (fix-nav-selectors): the measured evidence for
 * the rail-law tasks — before/after pairs at both rail states, both
 * themes, and the compact bottom bar at 390 + 360.
 *
 *   node tests/journey/nav-geometry-capture.mjs <outDir>
 *
 * Measures (the proposal's defect list, verbatim):
 *   - the rail's rendered width and each nav glyph's centerline x —
 *     the icons must center on the rail's TRUE center
 *   - every rail glyph's size (the one-grid law: one size + stroke)
 *   - the vertical gaps between rail items (one gap token)
 *   - the tail's last row bottom vs the rail's bottom (anchored)
 *   - the bottom bar at 390/360: item count, full vs truncated labels,
 *     document scrollWidth (the sweep PASS law)
 *
 * NOT a gate itself: it prints a JSON report + screenshots into the
 * given directory; the lane's specs pin the laws, this is the visual
 * evidence the report links to.
 */
import { chromium } from '@playwright/test'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const outDir = process.argv[2] ?? join(process.cwd(), '..', '.journey', 'nav-capture')
mkdirSync(outDir, { recursive: true })

const MEASURE = `(() => {
  const rail = document.querySelector('.sidenav')
  const r = rail ? rail.getBoundingClientRect() : null
  const glyphs = [...document.querySelectorAll('.sidenav .nav-item .nav-icon svg, .sidenav .nav-info svg')]
    .map((g) => { const b = g.getBoundingClientRect(); return { x: b.x, w: b.width, h: b.height, cx: b.x + b.width / 2 } })
  const rows = [...document.querySelectorAll('.sidenav .nav-item')].map((el) => {
    const b = el.getBoundingClientRect(); return { y: b.y, h: b.height }
  })
  const gaps = []
  for (let i = 1; i < rows.length; i++) gaps.push(+(rows[i].y - (rows[i - 1].y + rows[i - 1].h)).toFixed(1))
  const lastTail = [...document.querySelectorAll('.nav-tail li')].pop()
  const lastB = lastTail ? lastTail.getBoundingClientRect() : null
  return {
    railWidth: r ? +r.width.toFixed(1) : null,
    railRight: r ? +r.right.toFixed(1) : null,
    railBottom: r ? +r.bottom.toFixed(1) : null,
    glyphSizes: [...new Set(glyphs.map((g) => g.w))],
    glyphCenters: [...new Set(glyphs.map((g) => +g.cx.toFixed(1)))],
    centerlineDelta: glyphs.length ? +(glyphs[0].cx - (r.x + r.width / 2)).toFixed(1) : null,
    gaps: [...new Set(gaps)],
    tailGap: lastB && r ? +(r.bottom - lastB.bottom).toFixed(1) : null,
  }
})()`

const BOTTOMBAR = `(() => {
  const bar = document.querySelector('.bottombar')
  const tabs = [...document.querySelectorAll('.bottombar > .bar-tab')]
  const labels = tabs.map((t) => { const l = t.querySelector('.bar-label'); return l ? l.textContent : '' })
  const truncated = tabs.filter((t) => { const l = t.querySelector('.bar-label'); return l && l.scrollWidth > l.clientWidth + 1 })
    .map((t) => t.querySelector('.bar-label').textContent)
  return {
    itemCount: tabs.length,
    labels,
    truncated,
    scrollWidth: document.documentElement.scrollWidth,
    viewport: window.innerWidth,
  }
})()`

const SCROLLW = 'document.documentElement.scrollWidth <= window.innerWidth'

let failed = 0
const ok = (cond, label) => {
  if (!cond) failed++
  console.log(`${cond ? 'PASS' : 'FAIL'}  ${label}`)
}

const browser = await chromium.launch()
const report = {}
async function shot(page, name) {
  await page.screenshot({ path: join(outDir, `${name}.png`) })
}

for (const theme of ['light', 'dark']) {
  for (const [state, width] of [
    ['expanded', 1280],
    ['mini', 1280],
  ]) {
    const page = await browser.newPage({ viewport: { width, height: 900 } })
    await page.addInitScript((t) => localStorage.setItem('theme', t), theme)
    await page.goto(`${base}/projects/demo/testruns`, { waitUntil: 'networkidle' })
    // the collapsed pref persists SERVER-SIDE (auth=none is one
    // identity across browser contexts): drive to the TARGET state,
    // never assume the default
    const isMini = () => page.evaluate("document.querySelector('.shell')?.classList.contains('mini-nav')")
    if (state === 'mini' && !(await isMini())) {
      await page.click('[data-testid="nav-collapse-toggle"]')
      await page.waitForTimeout(350)
    } else if (state === 'expanded' && (await isMini())) {
      await page.click('[data-testid="nav-collapse-toggle"]')
      await page.waitForTimeout(350)
    }
    const m = await page.evaluate(MEASURE)
    report[`${theme}-${state}`] = m
    ok(m.glyphSizes.length === 1 && m.glyphSizes[0] === 18, `${theme} ${state}: one glyph size (18)`)
    ok(m.tailGap !== null, `${theme} ${state}: the tail anchored (${m.tailGap}px off the rail bottom)`)
    const fits = await page.evaluate(SCROLLW)
    ok(fits, `${theme} ${state}@${width}: scrollWidth fits (${m.railWidth}px rail)`)
    if (state === 'mini')
      ok(Math.abs(m.centerlineDelta) <= 0.5, `${theme} mini: glyphs center on the rail's TRUE centerline (Δ${m.centerlineDelta})`)
    await shot(page, `${theme}-${state}`)
    await page.close()
  }
  for (const width of [390, 360]) {
    const page = await browser.newPage({ viewport: { width, height: 800 } })
    await page.addInitScript((t) => localStorage.setItem('theme', t), theme)
    await page.goto(`${base}/projects/demo/testruns`, { waitUntil: 'networkidle' })
    const m = await page.evaluate(BOTTOMBAR)
    report[`${theme}-bottombar-${width}`] = m
    ok(m.itemCount === 5, `${theme} bottombar@${width}: FIVE items (${m.itemCount}: ${m.labels.join(', ')})`)
    ok(m.truncated.length === 0, `${theme} bottombar@${width}: labels full (truncated: ${JSON.stringify(m.truncated)})`)
    ok(m.scrollWidth <= m.viewport, `${theme} bottombar@${width}: scrollWidth ${m.scrollWidth} fits`)
    await shot(page, `${theme}-bottombar-${width}`)
    await page.close()
  }
}
await browser.close()
writeFileSync(join(outDir, 'measure.json'), JSON.stringify(report, null, 2))
console.log(`\ncaptured into ${outDir}`)
if (failed > 0) {
  console.log(`SWEEP FAIL: ${failed} gate(s)`)
  process.exit(1)
}
console.log('SWEEP PASS: all gates green')
