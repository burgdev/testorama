/**
 * The S1b FOCUS + REDUCED-MOTION evidence captures (add-design-system
 * task 1b.9, fix round — review finding 7): the halo-ring composition
 * and the motion re-step need eyes-on evidence the static page pairs
 * cannot give —
 *
 *   1. focus-tree:      a selected+focused TreeNodeRow — the selection
 *                       bar AND the inset ring BOTH paint (review
 *                       finding 2: the layer order keeps the bar on
 *                       top of the ring, on screen not just in code)
 *   2. focus-dopen:     a selected RegistryRow whose .dopen button
 *                       holds keyboard focus — the button paints NO
 *                       row mark (review finding 1: the @property seal
 *                       stops --tor-row-mark reaching the child; the
 *                       button's ONLY indicator is its own outline)
 *   3. focus-primary:   a focused .tor-btn.primary — the free-standing
 *                       halo ring (2px gap + 2px focus color)
 *   4. reduced-motion:  one capture with the §6.4 re-step ASSERTED in
 *                       the console (ambient carriers animation:none,
 *                       --tor-motion-draw 0ms) — every pair shot runs
 *                       under the same emulation, this one carries the
 *                       assertions next to it
 *
 * Focus is REAL keyboard focus: one Tab press establishes the keyboard
 * modality, then element.focus() — :focus-visible's heuristic applies.
 * Each capture ASSERTS the computed styles it claims to evidence and
 * exits non-zero on a miss (evidence that cannot fail is not evidence).
 *
 * Same determinism recipe as the pairs (frozen clock, 1440×900,
 * bundled fonts). Usage (the journey server must be up and seeded):
 *   node tests/visual/capture-focus.mjs
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const outDir = join(process.cwd(), '..', '_work', 'design-pairs', 's1b', 'focus')
mkdirSync(outDir, { recursive: true })

const failures = []
function check(label, ok, detail) {
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${label} — ${detail}`)
  if (!ok) failures.push(label)
}

async function findRun(ref) {
  const res = await fetch(`${base}/api/v1/projects/demo/testruns?limit=100&show=hidden`)
  const run = ((await res.json()).data ?? []).find((r) => r.externalRef === ref)
  if (!run) throw new Error(`run ${ref} not found — seed first (just _journey-serve)`)
  return run.id
}

async function frozenNow() {
  const res = await fetch(`${base}/api/v1/projects/demo/testruns?limit=1`)
  const raw = ((await res.json()).data ?? [])[0]?.createdAt
  return (raw == null ? Date.now() : new Date(raw).getTime()) + 2 * 60_000
}

/** keyboard modality → focus → assert :focus-visible matched */
async function keyboardFocus(page, selector) {
  await page.keyboard.press('Tab')
  await page.locator(selector).focus()
  return page.evaluate((sel) => {
    const el = document.querySelector(sel)
    return { focused: document.activeElement === el, focusVisible: el?.matches(':focus-visible') }
  }, selector)
}

/** the theme boot + settle (no reduced-motion emulation here: the
 *  focus shots evidence the ring, not the motion re-step) */
async function open(page, theme, path, testid) {
  await page.emulateMedia({ colorScheme: theme })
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
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(600)
}

const browser = await chromium.launch()
try {
  const now = await frozenNow()
  const runId = await findRun('ci-nightly#1')
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
  await page.clock.install({ time: new Date(now) })

  // ── 1. the selected+focused tree row: bar + ring BOTH visible ──────
  // (candidate D: the ring is the INSET 1px layer now — 2px bar tops it)
  await open(page, 'light', `/projects/demo/testruns/${runId}/report`, 'testrun-report')
  const leaf = page.locator('.trow.leaf').first()
  await leaf.click() // selects (→ .tor-row-on) and makes it the roving tab stop
  await page.waitForTimeout(250)
  const sel = '.trow.tor-row-on'
  const f1 = await keyboardFocus(page, sel)
  const rowShadow = await page.evaluate((s) => getComputedStyle(document.querySelector(s)).boxShadow, sel)
  await page.screenshot({ path: join(outDir, 'focus-tree-light.png'), clip: { x: 0, y: 0, width: 760, height: 900 } })
  check('focus-tree: row matches :focus-visible', f1.focusVisible, JSON.stringify(f1))
  check(
    'focus-tree: the SELECTION BAR paints (layer 1, on top — review finding 2)',
    rowShadow.startsWith('rgb') && /inset/.test(rowShadow.split(', rgb')[0] ?? ''),
    `box-shadow: ${rowShadow}`,
  )
  const layers = rowShadow.split(/,\s*(?=rgb|inset)/).length
  check('focus-tree: bar AND ring compose (2+ shadow layers)', layers >= 2, `${layers} layers: ${rowShadow}`)
  check(
    'focus-tree: the inset ring is 1px (candidate D)',
    /0px 0px 0px 1px inset/.test(rowShadow),
    `box-shadow: ${rowShadow}`,
  )

  // ── 2. the selected row's focused .dopen button: NO leaked mark ────
  await open(page, 'light', '/projects/demo/defects', 'defect-list')
  // opening the first row's title selects it (the master-detail's
  // current row → .tor-row-on; works in the list AND the table mode)
  await page.locator('.dopen').first().click()
  await page.waitForTimeout(250)
  const f2 = await keyboardFocus(page, '.tor-row-on .dopen')
  const btn = await page.evaluate(() => {
    const el = document.querySelector('.tor-row-on .dopen')
    const cs = getComputedStyle(el)
    const row = getComputedStyle(document.querySelector('.tor-row-on'))
    return { btnShadow: cs.boxShadow, btnOutline: `${cs.outlineWidth} ${cs.outlineStyle} ${cs.outlineColor}`, rowShadow: row.boxShadow }
  })
  await page.screenshot({ path: join(outDir, 'focus-dopen-light.png'), clip: { x: 0, y: 0, width: 900, height: 520 } })
  check('focus-dopen: button matches :focus-visible', f2.focusVisible, JSON.stringify(f2))
  check(
    'focus-dopen: button paints NO row mark (the @property seal — review finding 1; candidate D: the button IS a .tor-ring-inset carrier, its own 1px inset ring is the one mark that belongs on it)',
    !/2px 0px 0px 0px inset/.test(btn.btnShadow),
    `button box-shadow: ${btn.btnShadow}`,
  )
  check('focus-dopen: the ROW still paints its bar', /inset/.test(btn.rowShadow), `row box-shadow: ${btn.rowShadow}`)
  check(
    'focus-dopen: the button keeps its own indicator (the 1px inset ring; outer outline off)',
    /none/.test(btn.btnOutline) && /0px 0px 0px 1px inset/.test(btn.btnShadow),
    `outline: ${btn.btnOutline}; box-shadow: ${btn.btnShadow}`,
  )

  // ── 3. the focused primary button: the free-standing ring ───────
  // (candidate D, 2026-11-22: the ring is an OUTLINE now — 1px wide,
  // 2px offset; the box-shadow halo is retired)
  await open(page, 'light', '/projects/demo/milestones', 'milestone-create-toggle')
  const f3 = await keyboardFocus(page, '[data-testid="milestone-create-toggle"]')
  const halo = await page.evaluate(() => {
    const el = document.querySelector('[data-testid="milestone-create-toggle"]')
    const cs = getComputedStyle(el)
    return { shadow: cs.boxShadow, outline: `${cs.outlineWidth} ${cs.outlineStyle} ${cs.outlineColor}`, offset: cs.outlineOffset }
  })
  await page.screenshot({ path: join(outDir, 'focus-primary-light.png'), clip: { x: 0, y: 0, width: 640, height: 360 } })
  check('focus-primary: button matches :focus-visible', f3.focusVisible, JSON.stringify(f3))
  check(
    'focus-primary: the ring paints as OUTLINE (1px solid, the focus color)',
    halo.outline.includes('solid') && halo.outline !== 'none',
    `outline: ${halo.outline}`,
  )
  check(
    'focus-primary: the ring is 1px at a 2px offset (candidate D)',
    halo.outline.startsWith('1px') && halo.offset === '2px',
    `outline: ${halo.outline}; offset: ${halo.offset}`,
  )
  check(
    'focus-primary: no VISIBLE halo layer remains (only the composed empty fallbacks)',
    halo.shadow === 'none' || /^rgba\(0, 0, 0, 0\) 0px 0px 0px 0px(, rgba\(0, 0, 0, 0\) 0px 0px 0px 0px)*$/.test(halo.shadow),
    `box-shadow: ${halo.shadow}`,
  )

  // ── 4. the reduced-motion capture, with the re-step ASSERTED ──────
  for (const theme of ['light', 'dark']) {
    await open(page, theme, '/projects/demo/testruns', 'runs-view-cards')
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.waitForTimeout(400) // the token re-step applies on the next frame
    const m = await page.evaluate(() => {
      const root = getComputedStyle(document.documentElement)
      const dot = document.querySelector('.tor-live-dot')
      return {
        draw: root.getPropertyValue('--tor-motion-draw').trim(),
        ambient: root.getPropertyValue('--tor-motion-ambient').trim(),
        dotAnim: dot ? getComputedStyle(dot).animationName : 'no dot on page',
        base: root.getPropertyValue('--tor-motion-base').trim(),
      }
    })
    await page.screenshot({ path: join(outDir, `reduced-motion-runs-${theme}.png`) })
    check(`reduced-motion (${theme}): --tor-motion-draw re-stepped to 0ms`, m.draw === '0ms', `draw=${m.draw}`)
    check(`reduced-motion (${theme}): --tor-motion-ambient re-stepped to 0s`, m.ambient === '0s', `ambient=${m.ambient}`)
    check(`reduced-motion (${theme}): entrances are the 80ms opacity fade`, m.base === '80ms', `base=${m.base}`)
    check(`reduced-motion (${theme}): the live dot loop is OFF`, m.dotAnim === 'none', `animation-name=${m.dotAnim}`)
  }

  await page.close()
} finally {
  await browser.close()
}
if (failures.length) {
  console.error(`focus evidence: ${failures.length} assertion(s) FAILED — see PASS/FAIL lines above`)
  process.exit(1)
}
console.log(`focus evidence: all assertions PASS → ${outDir}`)
