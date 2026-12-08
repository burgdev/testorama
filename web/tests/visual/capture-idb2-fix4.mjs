/**
 * idb2 lane, improve-dashboards-2 FIX ROUND 4 (the opus UI review's three P1s
 * and one P2): the cells each finding is read by — captured by hand against
 * the lane's private server (port 8834) on a CLEAN seed, a fresh context each
 * shot (localStorage cleared), reduced motion, both themes where the finding
 * is a colour.
 *
 *   O3-B   the shipped Quality template's "testRuns by verdict" tile in Bars
 *          and in Horizontal bars, at 1440, both themes: failed never the
 *          categorical green beside the red "new fails"
 *   F-OP-2 the solo widget page at 390 under a COARSE pointer, both themes,
 *          and under a fine one (the bar keeps its 36 there)
 *   F-OP-3 the narrow strip on a DIRECT LOAD of the last of six long-named
 *          boards at 900, 820 and 700: the active tab inside the scroller
 *   F-OP-4 the wide strip with the active board the prefix's LAST member:
 *          short names at 1150, long names at 1440 — the tab and its ⋯ whole
 *
 * Every fixture is deleted in the finally, a failed cell included.
 * usage: cd web && TOR_JOURNEY_BASE=http://127.0.0.1:8834 node tests/visual/capture-idb2-fix4.mjs
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8834'
const OUT = process.env.SHEETS_OUT ?? process.env.HOME + '/.tmp-ci/idb2-fix4-sheets'
mkdirSync(OUT, { recursive: true })
const P = '/api/v1/projects/demo/dashboards'

async function templates() {
  const list = await fetch(`${BASE}${P}/templates`).then((r) => r.json())
  return list.data ?? []
}
async function createBoards(names, doc, project = 'demo') {
  const ids = []
  for (const name of names) {
    const created = await fetch(`${BASE}/api/v1/projects/${project}/dashboards`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name, doc }) }).then((r) => r.json())
    const id = created?.data?.id ?? created?.id
    if (id) ids.push(id)
  }
  return ids
}
async function deleteBoards(ids, project = 'demo') {
  for (const id of ids) await fetch(`${BASE}/api/v1/projects/${project}/dashboards/${id}`, { method: 'DELETE' })
}
/** the strip order the app shows a fresh viewer: position, then name */
async function stripOrder(ids, project = 'demo') {
  const list = await fetch(`${BASE}/api/v1/projects/${project}/dashboards`).then((r) => r.json())
  return (list.data ?? []).filter((d) => ids.includes(d.id)).sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
}

const browser = await chromium.launch()
let n = 0
async function open({ path, width, height = 800, theme = 'light', coarse = false }) {
  const context = await browser.newContext({ viewport: { width, height }, reducedMotion: 'reduce', hasTouch: coarse, isMobile: coarse, colorScheme: theme })
  const page = await context.newPage()
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await page.addInitScript((t) => { try { localStorage.setItem('testorama.theme', t) } catch { /* private mode */ } }, theme)
  await page.goto(BASE + path)
  return { context, page }
}
async function shoot(name, page, clip) {
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(900) // the strip's scroll and ResizeObserver settle
  await page.screenshot({ path: join(OUT, `${name}.png`), fullPage: false, ...(clip ? { clip } : {}) })
  n++
  console.log(`shot ${name}`)
}
async function stripReading(page) {
  return page.evaluate(() => {
    const s = document.querySelector('.dtabs-list')
    const a = s?.querySelector('[aria-selected="true"]')
    const m = document.querySelector('.dtab-menu')
    const r = (e) => (e ? [Math.round(e.getBoundingClientRect().left), Math.round(e.getBoundingClientRect().right)] : null)
    return { scrollLeft: s ? Math.round(s.scrollLeft) : null, scroller: r(s), active: r(a), menu: r(m), more: document.querySelector('.more-trigger')?.textContent?.trim() ?? null }
  })
}

const SHORT = ['Quality', 'Flaky tests', 'Last test runs', 'Nightly', 'Releases', 'Mobile']
const LONG = ['Acceptance Flow Board One', 'Acceptance Flow Board Two', 'Acceptance Flow Board Three', 'Acceptance Flow Board Four', 'Acceptance Flow Board Five', 'Acceptance Flow Board Six']
const SEVEN = [...LONG, 'Acceptance Flow Board Seven']
// the reviewer's own fixture for the 1150 cell: seven short names, so the
// trigger reads "More 1" and the cluster narrows the scroller to 875
const SEVEN_SHORT = [...SHORT, 'Smoke']
const readings = []
let ids = []
try {
  const tpls = await templates()
  const quality = tpls.find((t) => /quality/i.test(t.name ?? t.doc?.name ?? '')) ?? tpls[0]
  if (!quality?.doc) throw new Error('no template served')

  // ── O3-B: the shipped Quality template's verdict tile, Bars and Horizontal bars ──
  ids = await createBoards(['F4 Quality'], quality.doc)
  for (const theme of ['light', 'dark']) {
    const { context, page } = await open({ path: `/projects/demo/dashboards/${ids[0]}`, width: 1440, height: 1000, theme })
    await page.getByTestId('dashboard-grid').waitFor({ state: 'visible', timeout: 20000 })
    const tile = page.locator('[data-testid^="widget-"]').filter({ hasText: 'by verdict' }).first()
    await tile.waitFor({ state: 'visible', timeout: 20000 }).catch(() => {})
    await shoot(`o3b-quality-1440-${theme}`, page)
    for (const form of ['Horizontal bars', 'Bars']) {
      await tile.locator('.wform').click()
      await page.locator('[role="menuitemradio"], [role="menuitem"], [role="option"]').filter({ hasText: form }).first().click()
      await page.waitForTimeout(1200)
      await tile.screenshot({ path: join(OUT, `o3b-quality-verdict-${form.replace(/\s+/g, '-')}-${theme}.png`) })
      n++
      console.log(`shot o3b-quality-verdict-${form.replace(/\s+/g, '-')}-${theme}`)
    }
    await context.close()
  }
  await deleteBoards(ids)

  // ── F-OP-2: the solo widget page at 390, coarse (both themes) and fine ──
  ids = await createBoards(['F4 widget page'], quality.doc, 'mobile')
  const board = (await fetch(`${BASE}/api/v1/projects/mobile/dashboards/${ids[0]}`).then((r) => r.json())).data
  const wid = (board.doc?.widgets ?? board.document?.widgets ?? []).at(-1)?.id
  for (const [theme, coarse] of [['light', true], ['dark', true], ['light', false]]) {
    const { context, page } = await open({ path: `/projects/mobile/dashboards/${ids[0]}/widgets/${wid}`, width: 390, height: 844, theme, coarse })
    await page.getByTestId('board-widget-back').waitFor({ state: 'visible', timeout: 20000 })
    const hit = await page.evaluate(() => { const a = document.querySelector('[data-testid="board-widget-back"]'); const r = a.getBoundingClientRect(); const cx = r.left + r.width / 2; let top = null, bot = null; for (let y = 0; y < 120; y += 0.5) { const e = document.elementFromPoint(cx, y); const on = e && (e === a || a.contains(e)); if (on && top === null) top = y; if (on) bot = y } return { box: [r.left, r.top, r.width, r.height].map((v) => Math.round(v * 10) / 10), tap: [top, bot, bot - top + 0.5].map((v) => (v === null ? null : Math.round(v * 10) / 10)), bar: Math.round(document.querySelector('.bw-title').getBoundingClientRect().height), coarse: matchMedia('(pointer: coarse)').matches } })
    await shoot(`fop2-solo-390-${coarse ? 'coarse' : 'fine'}-${theme}`, page, { x: 0, y: 0, width: 390, height: 300 })
    readings.push({ cell: `F-OP-2 390 ${coarse ? 'coarse' : 'fine'} ${theme}`, ...hit })
    await context.close()
  }
  await deleteBoards(ids, 'mobile')

  // ── F-OP-3: the narrow strip on a direct load of the last of six long-named boards ──
  ids = await createBoards(LONG, quality.doc)
  let sorted = await stripOrder(ids)
  for (const width of [900, 820, 700]) {
    for (const theme of width === 900 ? ['light', 'dark'] : ['light']) {
      const { context, page } = await open({ path: `/projects/demo/dashboards/${sorted[5].id}`, width, theme })
      await page.getByTestId('dashboard-tabs').waitFor({ state: 'visible', timeout: 20000 })
      await shoot(`fop3-strip-${width}-${theme}`, page, { x: 0, y: 0, width, height: 260 })
      // READ AFTER THE SETTLE, like the sheet: the first scroll is clamped while the
      // scroller is still 19px wide and the observer's re-scroll lands ~20ms later
      readings.push({ cell: `F-OP-3 direct load @${width} ${theme}`, ...(await stripReading(page)) })
      await context.close()
    }
  }
  await deleteBoards(ids)

  // ── F-OP-4: the active board the prefix's last member — short names at 1150, long at 1440 ──
  ids = await createBoards(SEVEN_SHORT, quality.doc)
  sorted = await stripOrder(ids)
  for (const theme of ['light', 'dark']) {
    const { context, page } = await open({ path: `/projects/demo/dashboards/${sorted.find((b) => b.name === 'Releases').id}`, width: 1150, theme })
    await page.getByTestId('dashboard-tabs').waitFor({ state: 'visible', timeout: 20000 })
    await shoot(`fop4-strip-short-1150-${theme}`, page, { x: 0, y: 0, width: 1150, height: 260 })
    readings.push({ cell: `F-OP-4 short @1150 "Releases" ${theme}`, ...(await stripReading(page)) })
    await context.close()
  }
  await deleteBoards(ids)
  ids = await createBoards(SEVEN, quality.doc)
  sorted = await stripOrder(ids)
  for (const theme of ['light', 'dark']) {
    // the strip order is alphabetical: "…Seven" is the prefix's LAST member at 1440
    const { context, page } = await open({ path: `/projects/demo/dashboards/${sorted.find((b) => b.name.endsWith('Seven')).id}`, width: 1440, theme })
    await page.getByTestId('dashboard-tabs').waitFor({ state: 'visible', timeout: 20000 })
    await shoot(`fop4-strip-long-1440-${theme}`, page, { x: 0, y: 0, width: 1440, height: 260 })
    readings.push({ cell: `F-OP-4 long @1440 "…Seven" ${theme}`, ...(await stripReading(page)) })
    await context.close()
  }
} finally {
  await deleteBoards(ids)
  await browser.close()
}
for (const r of readings) console.log(JSON.stringify(r))
console.log(`${n} shots in ${OUT}`)
