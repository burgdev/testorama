/**
 * idb2 lane, improve-dashboards-2 FIX ROUND 6 (the previous lane's R-1): the no value mute is decided
 * by the no-value LEVEL'S OWN PART at any depth, never by the joined label. Captured by hand against
 * the lane's private server (port 8864) on a CLEAN seed, a fresh context each shot (localStorage
 * cleared), reduced motion, both themes, at 1440. The seed's MIXED dimension is `label.suite` (nine
 * runs without a suite label, seven with); the three orders put that level FIRST, in the MIDDLE and
 * LAST, in every form that mutes:
 *
 *   r6-first / middle / last  the counts bar in Bars, Horizontal bars and Donut, one board per order
 *   r6-leaves                 the grouped pie's horizontal bars (one bar per LEAF) under the three orders
 *   r6-trend                  the grouped trend under the three orders (its leaf LABELS mute; its series
 *                             are statuses and keep their hues)
 *   r6-build                  lifecycle,verdict,build: the demo's every run lacks a build, so under
 *                             the law the whole tile mutes — the consequence, named in design 4
 *   r6-control                verdict,label.suite (two levels): the level-2 no value series muted, the
 *                             law as it already stood
 *
 * Each tile's canvas is tallied by hue (the scheme's muted text token — the muted neutral the marks
 * take —, its status entries, the categorical ramp's first four, statusColor's fallback grey) and
 * printed as one JSON line per tile. Every fixture is deleted in the finally, a failed cell included.
 * PHASE=<word> prefixes the sheet names (a before/after pair on one seed).
 * usage: cd web && TOR_JOURNEY_BASE=http://127.0.0.1:8864 node tests/visual/capture-idb2-fix6.mjs
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8864'
const OUT = process.env.SHEETS_OUT ?? process.env.HOME + '/.tmp-ci/idb2-fix6-sheets'
const PHASE = process.env.PHASE ? `${process.env.PHASE}/` : ''
mkdirSync(join(OUT, PHASE), { recursive: true })
const P = '/api/v1/projects/demo/dashboards'

const FIRST = 'label.suite,lifecycle,verdict'
const MIDDLE = 'lifecycle,label.suite,verdict'
const LAST = 'lifecycle,verdict,label.suite'
const CONTROL = 'verdict,label.suite'
const BUILD = 'lifecycle,verdict,build'
/** one tile: the grouping in its title, the form in the document (no switch clicked) */
const tile = (id, type, groupBy, form, x) => ({ id, type, title: `${groupBy}${form ? ` · ${form}` : ''}`, gridPos: { x, y: 0, w: 8, h: 9 }, query: { source: 'runs', groupBy, window: { limit: 20 } }, ...(form ? { display: { form } } : {}) })
const row = (type, groupBy) => [tile('bars', type, groupBy, undefined, 0), tile('hbars', type, groupBy, 'horizontal-bars', 8), tile('donut', type, groupBy, 'donut', 16)]
const BOARDS = [
  ['r6-first', 'R6 first', row('counts-bar', FIRST)],
  ['r6-middle', 'R6 middle', row('counts-bar', MIDDLE)],
  ['r6-last', 'R6 last', row('counts-bar', LAST)],
  ['r6-leaves', 'R6 leaves', [tile('first', 'verdict-pie', FIRST, 'horizontal-bars', 0), tile('middle', 'verdict-pie', MIDDLE, 'horizontal-bars', 8), tile('last', 'verdict-pie', LAST, 'horizontal-bars', 16)]],
  ['r6-trend', 'R6 trend', [tile('first', 'verdict-trend', FIRST, undefined, 0), tile('middle', 'verdict-trend', MIDDLE, undefined, 8), tile('last', 'verdict-trend', LAST, undefined, 16)]],
  ['r6-build', 'R6 build', row('counts-bar', BUILD)],
  ['r6-control', 'R6 control', [tile('bars', 'counts-bar', CONTROL, undefined, 0), tile('donut', 'counts-bar', CONTROL, 'donut', 8), tile('pie', 'verdict-pie', CONTROL, undefined, 16)]],
]
/** the hues each tally names: the muted text token (the muted neutral the marks take), the scheme's chart-status entries, the ramp's first four, the fallback grey */
const HUES = {
  light: { muted: '#596463', failed: '#b50f21', broken: '#e68a80', passed: '#8ef2a0', skipped: '#c3cbd4', unknown: '#efbcff', unstable: '#f59e0b', ramp0: '#1fa96c', ramp1: '#046c73', ramp2: '#ffe04a', ramp3: '#a181ff', gray999: '#999999' },
  dark: { muted: '#a2afae', failed: '#ffaca5', broken: '#ad5b55', passed: '#31bd58', skipped: '#677281', unknown: '#b367d2', unstable: '#f59e0b', ramp0: '#27ca85', ramp1: '#2f989c', ramp2: '#c99f00', ramp3: '#8764e0', gray999: '#999999' },
}

async function createBoards(names, doc, project = 'demo') {
  const ids = []
  for (const name of names) {
    const created = await fetch(`${BASE}/api/v1/projects/${project}/dashboards`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name, doc }) }).then((r) => r.json())
    const id = created?.data?.id ?? created?.id
    if (id) ids.push(id)
    else throw new Error(`create failed for ${name}: ${JSON.stringify(created).slice(0, 200)}`)
  }
  return ids
}
async function deleteBoards(ids, project = 'demo') {
  for (const id of ids) await fetch(`${BASE}/api/v1/projects/${project}/dashboards/${id}`, { method: 'DELETE' })
}
async function boardId(name) {
  const list = await fetch(`${BASE}${P}`).then((r) => r.json())
  return (list.data ?? []).find((d) => d.name === name)?.id
}

const browser = await chromium.launch()
let n = 0
async function open({ path, theme }) {
  const context = await browser.newContext({ viewport: { width: 1440, height: 800 }, reducedMotion: 'reduce', colorScheme: theme })
  const page = await context.newPage()
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await page.addInitScript((t) => { try { localStorage.setItem('testorama.theme', t) } catch { /* private mode */ } }, theme)
  await page.goto(BASE + path)
  return { context, page }
}
/** the charts' first draw and the legends' layout settle: BEFORE any reading or shot (a tally taken early reads a ring mid-sweep) */
async function settle(page) {
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(1500)
}
async function shoot(name, page) {
  await page.screenshot({ path: join(OUT, PHASE, `${name}.png`), fullPage: false })
  n++
  console.log(`shot ${join(OUT, PHASE, `${name}.png`)}`)
}
/** the tile's canvas by hue: the named hues' pixel counts over the WHOLE canvas, and the six largest */
const tally = (page, wid, hues) => page.evaluate(({ wid, hues }) => {
  const el = document.querySelector(`[data-testid="widget-${wid}"]`)
  const cv = (el || document).querySelector('canvas')
  if (!cv) return null
  const d = cv.getContext('2d').getImageData(0, 0, cv.width, cv.height).data
  const m = {}
  for (let i = 0; i < d.length; i += 4) {
    if (d[i + 3] < 250) continue
    const h = '#' + [d[i], d[i + 1], d[i + 2]].map((x) => x.toString(16).padStart(2, '0')).join('')
    m[h] = (m[h] || 0) + 1
  }
  return { form: el.querySelector('.wform')?.getAttribute('title') ?? null, named: Object.fromEntries(Object.entries(hues).map(([k, v]) => [k, m[v] ?? 0])), top: Object.entries(m).sort((a, b) => b[1] - a[1]).slice(0, 6) }
}, { wid, hues })

const readings = []
let ids = []
try {
  for (const [, name, widgets] of BOARDS) ids.push(...(await createBoards([name], { version: 2, name, widgets })))
  for (const theme of ['light', 'dark']) {
    for (const [cell, name, widgets] of BOARDS) {
      const id = await boardId(name)
      const { context, page } = await open({ path: `/projects/demo/dashboards/${id}`, theme })
      await page.getByTestId('dashboard-grid').waitFor({ state: 'visible', timeout: 20000 })
      await page.waitForFunction(() => document.querySelectorAll('[data-testid^="widget-"] canvas').length >= 3, null, { timeout: 20000 }).catch(() => {})
      await settle(page)
      for (const w of widgets) {
        const t = await tally(page, w.id, HUES[theme])
        readings.push({ cell, theme, widget: w.id, groupBy: w.query.groupBy, form: t?.form ?? null, hues: t?.named ?? null, top: t?.top ?? null })
      }
      await shoot(`${cell}-1440-${theme}`, page)
      await context.close()
    }
  }
} finally {
  await deleteBoards(ids)
  await browser.close()
}
for (const r of readings) console.log(JSON.stringify(r))
console.log(`${n} shots in ${join(OUT, PHASE)}`)
