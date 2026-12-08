/**
 * idb2 lane, improve-dashboards-2 FIX ROUND 5 (the round-4 spot check's F-SPOT-1, P1, and
 * F-SPOT-2, P2): a mark routes through the status law by the value AT the verdict level among
 * its own levels, wherever that level sits, never by the levels' joined label. The cells each
 * finding is read by, captured by hand against the lane's private server (port 8864) on a CLEAN
 * seed, a fresh context each shot (localStorage cleared), reduced motion, both themes, at 1440:
 *
 *   F-SPOT-1  three levels with the verdict in the MIDDLE (lifecycle,verdict,build), FIRST
 *             (verdict,lifecycle,build) and LAST (lifecycle,build,verdict): the counts bar in
 *             Bars, in Horizontal bars and in Donut, one board per order; the grouped pie's
 *             horizontal bars (one bar per LEAF) under the three orders; the grouped trend
 *   F-SPOT-2  the two-ring donut under lifecycle,verdict beside the same tile's Bars and the
 *             grouped pie: a verdict level's slices in its status hue in every ring
 *
 * Each tile's canvas is tallied by hue (the scheme's status entries, the categorical ramp's
 * first four, statusColor's fallback grey) and printed as one JSON line per tile.
 * Every fixture is deleted in the finally, a failed cell included.
 * usage: cd web && TOR_JOURNEY_BASE=http://127.0.0.1:8864 node tests/visual/capture-idb2-fix5.mjs
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8864'
const OUT = process.env.SHEETS_OUT ?? process.env.HOME + '/.tmp-ci/idb2-fix5-sheets'
mkdirSync(OUT, { recursive: true })
const P = '/api/v1/projects/demo/dashboards'

const FIRST = 'verdict,lifecycle,build'
const MIDDLE = 'lifecycle,verdict,build'
const LAST = 'lifecycle,build,verdict'
/** one tile: the grouping in its title, the form in the document (no switch clicked) */
const tile = (id, type, groupBy, form, x) => ({ id, type, title: `${groupBy}${form ? ` · ${form}` : ''}`, gridPos: { x, y: 0, w: 8, h: 9 }, query: { source: 'runs', groupBy, window: { limit: 20 } }, ...(form ? { display: { form } } : {}) })
const row = (type, groupBy) => [tile('bars', type, groupBy, undefined, 0), tile('hbars', type, groupBy, 'horizontal-bars', 8), tile('donut', type, groupBy, 'donut', 16)]
const BOARDS = [
  ['fspot1-middle', 'F5 middle', row('counts-bar', MIDDLE)],
  ['fspot1-first', 'F5 first', row('counts-bar', FIRST)],
  ['fspot1-last', 'F5 last', row('counts-bar', LAST)],
  ['fspot1-leaves', 'F5 leaves', [tile('first', 'verdict-pie', FIRST, 'horizontal-bars', 0), tile('middle', 'verdict-pie', MIDDLE, 'horizontal-bars', 8), tile('last', 'verdict-pie', LAST, 'horizontal-bars', 16)]],
  ['fspot1-trend', 'F5 trend', [tile('first', 'verdict-trend', FIRST, undefined, 0), tile('middle', 'verdict-trend', MIDDLE, undefined, 8), tile('last', 'verdict-trend', LAST, undefined, 16)]],
  ['fspot2-tworing', 'F5 two-ring', [tile('bars', 'counts-bar', 'lifecycle,verdict', undefined, 0), tile('donut', 'counts-bar', 'lifecycle,verdict', 'donut', 8), tile('pie', 'verdict-pie', 'lifecycle,verdict', undefined, 16)]],
]
/** the hues each tally names: the scheme's chart-status entries, the ramp's first four, the fallback grey */
const HUES = {
  light: { failed: '#b50f21', broken: '#e68a80', passed: '#8ef2a0', skipped: '#c3cbd4', unknown: '#efbcff', unstable: '#f59e0b', ramp0: '#1fa96c', ramp1: '#046c73', ramp2: '#ffe04a', ramp3: '#a181ff', gray999: '#999999' },
  dark: { failed: '#ffaca5', broken: '#ad5b55', passed: '#31bd58', skipped: '#677281', unknown: '#b367d2', unstable: '#f59e0b', ramp0: '#27ca85', ramp1: '#2f989c', ramp2: '#c99f00', ramp3: '#8764e0', gray999: '#999999' },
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
  await page.screenshot({ path: join(OUT, `${name}.png`), fullPage: false })
  n++
  console.log(`shot ${name}`)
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
console.log(`${n} shots in ${OUT}`)
