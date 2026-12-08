/**
 * idb2 lane, improve-dashboards-2 FIX ROUND 3 (the final code review): the
 * cells the three code findings are read by — captured by hand against the
 * lane's private journey server (JOURNEY_PORT=8873) on a CLEAN seed, a
 * fresh context each shot (localStorage cleared), reduced motion, both
 * themes where the finding is a colour-free geometry.
 *
 *   F1  the wide strip with SIX boards and the active board the last in
 *       strip order (the first behind More): short names at 1024, 1150
 *       and 1280, long names at 1024 — the active tab and its ⋯ whole,
 *       the trigger's count the hidden count
 *   zen the seven-board zen fixture at 1024, 900 and 700 (pin 11's world)
 *   F4  the TV board and the solo widget page at 390 under a COARSE
 *       pointer: the tool-less header keeps its 8px
 *   (F3's first-frame and late-exit captures live in the round's logs:
 *    a screenshot cannot be frame-exact, the journeys' sampler is the pin)
 *
 * Every fixture is deleted in the finally, a failed cell included.
 * usage: cd web && TOR_JOURNEY_BASE=http://127.0.0.1:8873 node tests/visual/capture-idb2-fix3.mjs
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8873'
const OUT = process.env.SHEETS_OUT ?? process.env.HOME + '/.tmp-ci/idb2-fix3-sheets'
mkdirSync(OUT, { recursive: true })
const P = '/api/v1/projects/demo/dashboards'

async function template() {
  const templates = await fetch(`${BASE}${P}/templates`).then((r) => r.json())
  return templates.data?.[0]?.doc
}
async function createBoards(names, doc) {
  const ids = []
  for (const name of names) {
    const created = await fetch(`${BASE}${P}`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name, doc }) }).then((r) => r.json())
    const id = created?.data?.id ?? created?.id
    if (id) ids.push(id)
  }
  return ids
}
async function deleteBoards(ids) {
  for (const id of ids) await fetch(`${BASE}${P}/${id}`, { method: 'DELETE' })
}
/** the strip order the app shows a fresh viewer: position, then name */
async function stripOrder(ids) {
  const list = await fetch(`${BASE}${P}`).then((r) => r.json())
  return (list.data ?? []).filter((d) => ids.includes(d.id)).sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
}

const browser = await chromium.launch()
let n = 0
async function shoot(name, { path, width, height = 800, theme = 'light', coarse = false, settle = 'dashboard-tabs', clip, before }) {
  const context = await browser.newContext({ viewport: { width, height }, reducedMotion: 'reduce', hasTouch: coarse, isMobile: coarse })
  const page = await context.newPage()
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await page.addInitScript((t) => { try { localStorage.setItem('testorama.theme', t) } catch { /* private mode */ } }, theme)
  await page.goto(BASE + path)
  await page.getByTestId(settle).first().waitFor({ state: 'visible', timeout: 20000 }).catch(() => {})
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(700) // the strip's ResizeObserver measures
  if (before) await before(page)
  await page.screenshot({ path: join(OUT, `${name}.png`), fullPage: false, ...(clip ? { clip } : {}) })
  n++
  await context.close()
  console.log(`shot ${name}`)
}

const SHORT = ['Quality', 'Flaky tests', 'Last test runs', 'Nightly', 'Releases', 'Mobile']
const LONG = ['Acceptance Flow Board One', 'Acceptance Flow Board Two', 'Acceptance Flow Board Three', 'Acceptance Flow Board Four', 'Acceptance Flow Board Five', 'Acceptance Flow Board Six']
const SEVEN = [...LONG, 'Acceptance Flow Board Seven']
let ids = []
try {
  const doc = await template()
  if (!doc) throw new Error('no template served')

  // ── F1: the short-name fixture at 1024, 1150 and 1280, the active board the last in strip order ──
  ids = await createBoards(SHORT, doc)
  let sorted = await stripOrder(ids)
  for (const width of [1024, 1150, 1280]) {
    for (const theme of width === 1150 ? ['light'] : ['light', 'dark']) {
      await shoot(`f1-strip-short-${width}-${theme}`, { path: `/projects/demo/dashboards/${sorted[5].id}`, width, theme, clip: { x: 0, y: 0, width, height: 260 } })
    }
  }
  await deleteBoards(ids)
  // ── F1: the long-name fixture at 1024 ──
  ids = await createBoards(LONG, doc)
  sorted = await stripOrder(ids)
  await shoot('f1-strip-long-1024-light', { path: `/projects/demo/dashboards/${sorted[5].id}`, width: 1024, clip: { x: 0, y: 0, width: 1024, height: 260 } })
  await deleteBoards(ids)

  // ── zen: the seven-board fixture at 1024, 900 and 700 ──
  ids = await createBoards(SEVEN, doc)
  sorted = await stripOrder(ids)
  for (const width of [1024, 900, 700]) {
    for (const theme of width === 1024 ? ['light', 'dark'] : ['light']) {
      await shoot(`zen7-${width}-${theme}`, { path: `/projects/demo/dashboards/${sorted[0].id}?zen=1`, width, height: 700, theme, settle: 'tor-zen-exit' })
    }
  }
  await deleteBoards(ids)

  // ── F4: the TV board and the solo widget page at 390 under a coarse pointer ──
  ids = await createBoards(['F4 TV board'], doc)
  const board = (await fetch(`${BASE}${P}/${ids[0]}`).then((r) => r.json())).data
  const wids = (board.doc?.widgets ?? board.document?.widgets ?? []).map((w) => w.id)
  for (const theme of ['light', 'dark']) {
    await shoot(`f4-tv-390-coarse-${theme}`, { path: `/projects/demo/dashboards/${ids[0]}?zen=1&tv=1&group_by=verdict`, width: 390, height: 844, theme, coarse: true, settle: 'board-bare-header' })
  }
  await shoot('f4-solo-390-coarse-light', { path: `/projects/demo/dashboards/${ids[0]}/widgets/${wids[4] ?? wids[0]}?group_by=verdict`, width: 390, height: 844, coarse: true, settle: 'widget-t1' })
  await deleteBoards(ids)
} finally {
  await deleteBoards(ids)
  await browser.close()
}
console.log(`${n} shots in ${OUT}`)
