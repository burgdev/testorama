/**
 * idb2 lane, improve-dashboards-2 task 6.2: THE EVIDENCE SHEETS of
 * design 11 — the review's oracle shots, both themes, 1440 and 390,
 * localStorage cleared (a fresh context each shot), reduced-motion,
 * the frozen clock. Captured on THIS change's tree against the lane's
 * private journey server (JOURNEY_PORT=8873). The tiered reads
 * (glm did-it-render, sonnet the component states, opus the surface
 * audit) consume these files.
 *
 * usage: cd web && TOR_JOURNEY_BASE=http://127.0.0.1:8873 node tests/visual/capture-idb2-sheets.mjs
 */
import { chromium } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8873'
const OUT = process.env.SHEETS_OUT ?? process.env.HOME + '/.tmp-ci/idb2-sheets'
mkdirSync(OUT, { recursive: true })

// THE SCRATCH CLEANUP (the UI review's F-4): the build has no project
// DELETE endpoint, so the landing-empty step leaked an idb2-empty-*
// project into the journey DB every run — a leaked card shifts the
// projects-overview baselines on any fresh copy. The schema cascades
// (dashboards and the settings tables REFERENCES projects(id) ON DELETE CASCADE; milestones,
// testruns, test_cases and defects do not: a scratch project that received a run refuses the delete), so one
// row delete with foreign_keys ON takes the whole tree; node:sqlite is
// a build-time tool here and the write lands between shots, after the
// last scratch project's use.
const SCRATCH_IDS = []
async function deleteScratchProjects() {
  if (!SCRATCH_IDS.length) return
  const db = process.env.JOURNEY_DB ?? join(process.cwd(), '..', '.journey', 'testorama.db')
  try {
    const { DatabaseSync } = await import('node:sqlite')
    const store = new DatabaseSync(db)
    store.exec('PRAGMA foreign_keys = ON')
    const del = store.prepare('DELETE FROM projects WHERE id = ?')
    for (const id of SCRATCH_IDS) {
      const gone = del.run(id)
      console.log(`scratch cleaned: ${id} (${gone.changes} row, cascaded)`)
    }
    store.close()
  } catch (err) {
    console.warn(`scratch cleanup FAILED for ${SCRATCH_IDS.join(', ')} (${db}): ${err?.message ?? err} — delete the rows by hand or the projects-overview baselines shift`)
  }
}

const now = await (async () => {
  const res = await fetch(`${BASE}/api/v1/projects/demo/testruns?limit=1`)
  const body = await res.json()
  const raw = body.data?.[0]?.createdAt
  return (raw == null ? Date.now() : new Date(raw).getTime()) + 2 * 60_000
})()

async function mobileBoard() {
  const list = await fetch(`${BASE}/api/v1/projects/mobile/dashboards`).then((r) => r.json())
  if ((list.data ?? [])[0]?.id) return list.data[0].id
  const templates = await fetch(`${BASE}/api/v1/projects/mobile/dashboards/templates`).then((r) => r.json())
  const doc = (templates.data ?? []).find((t) => t.key === 'last-test-runs')?.doc
  const created = await fetch(`${BASE}/api/v1/projects/mobile/dashboards`, {
    method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name: doc.name, doc }),
  }).then((r) => r.json())
  return created?.data?.id ?? created?.id
}

async function demoBoard() {
  const list = await fetch(`${BASE}/api/v1/projects/demo/dashboards`).then((r) => r.json())
  const b = (list.data ?? []).find((d) => d.scope === 'project') ?? (list.data ?? [])[0]
  if (b) return b.id
  const templates = await fetch(`${BASE}/api/v1/projects/demo/dashboards/templates`).then((r) => r.json())
  const doc = (templates.data ?? [])[0]?.doc
  const created = await fetch(`${BASE}/api/v1/projects/demo/dashboards`, {
    method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name: doc.name, doc }),
  }).then((r) => r.json())
  return created?.data?.id ?? created?.id
}

const board = await mobileBoard()
const demo = await demoBoard()

// THE SEVEN-BOARD ZEN FIXTURE (the code review's F1, design 11): the
// lane's zen sheets carried ONE board — nothing hidden, no More
// trigger, so "pill clear" was true of the fixture, not of the strip.
// A scratch project with seven row-long boards shows the real law: at
// 1024 some tabs hide (the trigger renders beside the pill), at 900
// every tab scrolls and the strip's end meets the pill's corner.
async function sevenBoardZen() {
  const templates = await fetch(`${BASE}/api/v1/projects/demo/dashboards/templates`).then((r) => r.json())
  const doc = (templates.data ?? [])[0]?.doc
  const proj = await fetch(`${BASE}/api/v1/projects`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name: 'idb2-zen7-' + Date.now().toString(36) }) }).then((r) => r.json()).catch(() => null)
  const projId = proj?.data?.id ?? proj?.id
  if (!projId || !doc) return null
  SCRATCH_IDS.push(projId)
  let first = null
  const names = [
    'Acceptance Flow Board One', 'Acceptance Flow Board Two', 'Acceptance Flow Board Three',
    'Acceptance Flow Board Four', 'Acceptance Flow Board Five', 'Acceptance Flow Board Six',
    'Acceptance Flow Board Seven',
  ]
  for (const name of names) {
    const created = await fetch(`${BASE}/api/v1/projects/${projId}/dashboards`, {
      method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name, doc }),
    }).then((r) => r.json()).catch(() => null)
    const id = created?.data?.id ?? created?.id
    if (id && !first) first = id
  }
  return first ? { projId, boardId: first } : null
}
const zen7 = await sevenBoardZen()

// THE O3 FIXTURE: the demo board carries no counts-family widget, so
// the verdict-donut sheet rides a PERSONAL board in the demo project
// (the runs' home: a board on an empty scratch project renders empty
// slices) built from the quality template — its w5 is the counts-bar
// "testRuns by verdict": the cell switches it to the donut form with
// the board grouped by verdict, and the board is deleted in the finally
// (boards have a DELETE endpoint; projects do not).
let o3BoardId = ''
async function verdictDonutBoard() {
  const templates = await fetch(`${BASE}/api/v1/projects/demo/dashboards/templates`).then((r) => r.json())
  const doc = (templates.data ?? []).find((t) => t.key === 'quality')?.doc
  if (!doc) return
  const created = await fetch(`${BASE}/api/v1/projects/demo/dashboards`, {
    method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name: 'O3 verdict donut', scope: 'personal', doc }),
  }).then((r) => r.json()).catch(() => null)
  o3BoardId = created?.data?.id ?? created?.id ?? ''
}
await verdictDonutBoard()

const browser = await chromium.launch()
let n = 0

async function shoot(name, { theme = 'light', width = 1440, height = 900, path, settle = 'board-filter-bar', before, clockMs = 0 } = {}) {
  const context = await browser.newContext({ viewport: { width, height }, reducedMotion: 'reduce' })
  const page = await context.newPage()
  await page.clock.install({ time: new Date(now) })
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await page.addInitScript((t) => { try { localStorage.setItem('testorama.theme', t) } catch { /* private mode: the emulated colorScheme rules */ } }, theme)
  await page.goto(path.startsWith('http') ? path : BASE + path)
  await page.getByTestId(settle).first().waitFor({ state: 'visible', timeout: 20000 }).catch(() => {})
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(600)
  if (clockMs) await page.clock.runFor(clockMs)
  if (before) await before(page)
  await page.waitForTimeout(350)
  await page.screenshot({ path: join(OUT, `${name}.png`), fullPage: false })
  n++
  await context.close()
  console.log(`shot ${name}`)
}

try {
  for (const theme of ['light', 'dark']) {
    // the board at 1440: the form trigger at rest; then the "your view" mark
    await shoot(`11-board-1440-${theme}`, { theme, path: `/projects/mobile/dashboards/${board}`, settle: 'board-filter-bar' })
    await shoot(`11-board-1440-yourview-${theme}`, {
      theme, path: `/projects/mobile/dashboards/${board}`, settle: 'board-filter-bar',
      before: async (page) => { const t = page.getByTestId(/^widget-form-/).first(); await t.click(); await page.getByTestId(/^widget-form-.*-lines$/).first().click(); await page.waitForTimeout(500) },
    })
    // the families in bars and lines: failed against broken told apart
    await shoot(`11-families-lines-1440-${theme}`, {
      theme, path: `/projects/mobile/dashboards/${board}`, settle: 'board-filter-bar',
      before: async (page) => { const t = page.getByTestId(/^widget-form-/).first(); await t.click(); await page.getByTestId(/^widget-form-.*-lines$/).first().click(); await page.waitForTimeout(600) },
    })
    // zen at 1440: the tabs only, the pill clear, one name
    await shoot(`11-zen-1440-${theme}`, { theme, path: `/projects/mobile/dashboards/${board}?zen=1`, settle: 'dashboard-tabs' })
    // zen at 390: the tabs only
    await shoot(`11-zen-390-${theme}`, { theme, width: 390, height: 844, path: `/projects/mobile/dashboards/${board}?zen=1`, settle: 'dashboard-tabs' })
    // the SEVEN-BOARD zen sheets (the review's F1): the wide tier with
    // tabs hidden (the More trigger lives beside the pill) and the
    // narrow tier scrolled to its end (the strip's end at the pill's
    // corner) — the fixtures the one-board sheet could never exercise
    if (zen7) {
      await shoot(`11-zen-7boards-1024-${theme}`, { theme, width: 1024, height: 800, path: `/projects/${zen7.projId}/dashboards/${zen7.boardId}?zen=1`, settle: 'dashboard-tabs' })
      await shoot(`11-zen-7boards-narrow-900-${theme}`, {
        theme, width: 900, height: 800, path: `/projects/${zen7.projId}/dashboards/${zen7.boardId}?zen=1`, settle: 'dashboard-tabs',
        before: async (page) => { await page.evaluate(() => { const s = document.querySelector('.dtabs .dtabs-list'); if (s) s.scrollLeft = s.scrollWidth }) },
      })
    }
    // TV at 0s and 6s: no strip, the bar, the pill clear
    await shoot(`11-tv-0s-1440-${theme}`, { theme, path: `/projects/mobile/dashboards/${board}?zen=1&tv=1`, settle: 'board-bare-header' })
    await shoot(`11-tv-6s-1440-${theme}`, { theme, path: `/projects/mobile/dashboards/${board}?zen=1&tv=1`, settle: 'board-bare-header', clockMs: 4000 })
    // KPI tiles (the count, the Latest run line)
    await shoot(`11-kpi-1440-${theme}`, { theme, path: `/projects/mobile/dashboards/${board}`, settle: 'board-filter-bar' })
    // 390 on a board: the active chip leads, More counts the rest
    await shoot(`11-board-390-${theme}`, { theme, width: 390, height: 844, path: `/projects/demo/dashboards/${demo}`, settle: 'dashboard-tabs' })
    // grouped two levels at 390: the marks row under the title (the tile narrow)
    await shoot(`11-grouped-390-${theme}`, { theme, width: 390, height: 844, path: `/projects/demo/dashboards/${demo}?group_by=platform,verdict`, settle: 'board-filter-bar' })
    // the grouped table at 390: the compact key's parent line
    await shoot(`11-table-390-${theme}`, {
      theme, width: 390, height: 844, path: `/projects/demo/dashboards/${demo}?group_by=platform,verdict`, settle: 'board-filter-bar',
      before: async (page) => { const t = page.getByTestId(/^widget-form-/).first(); await t.click(); await page.getByTestId(/^widget-form-.*-table$/).first().click(); await page.waitForTimeout(600) },
    })
    // O3 (the opus re-confirmation's older bug): a counts DONUT grouped
    // by verdict: failed in the scheme's red, never the categorical green
    // (the demo board carries no counts widget: the sheet rides the
    // personal quality-template board, whose w5 is the counts-bar by
    // verdict; the board is deleted in the finally)
    if (o3BoardId) {
      await shoot(`11-verdict-donut-1440-${theme}`, {
        theme, path: `/projects/demo/dashboards/${o3BoardId}?group_by=verdict`, settle: 'board-filter-bar',
        before: async (page) => {
          const t = page.getByTestId('widget-form-w5')
          await t.scrollIntoViewIfNeeded()
          await t.click()
          await page.getByTestId('widget-form-w5-donut').click()
          await page.waitForTimeout(700)
          await t.evaluate((el) => el.closest('.widget')?.scrollIntoView({ block: 'center' }))
        },
      })
    }
    // fix round 2 (N1): the picker's CARD at 390 on the runs list and on the board bar
    await shoot(`11-picker-card-runs-390-${theme}`, {
      theme, width: 390, height: 844, path: `/projects/demo/testruns?group_by=verdict`, settle: 'runs-view-cards',
      before: async (page) => { await page.getByTestId('group-by-0').click(); await page.waitForTimeout(700) },
    })
    await shoot(`11-picker-card-board-390-${theme}`, {
      theme, width: 390, height: 844, path: `/projects/demo/dashboards/${demo}?group_by=verdict`, settle: 'board-filter-bar',
      before: async (page) => { await page.getByTestId('board-group-by-0').click(); await page.waitForTimeout(700) },
    })
    // More with no count, one entry per board (wide, the popover open)
    await shoot(`11-more-1440-${theme}`, {
      theme, path: `/projects/mobile/dashboards/${board}`, settle: 'board-filter-bar',
      before: async (page) => { await page.getByTestId('dashboard-more-trigger').click(); await page.waitForTimeout(400) },
    })
    // the widget page top-level: one title, the way back
    await shoot(`11-widget-top-1440-${theme}`, { theme, path: `/projects/mobile/dashboards/${board}/widgets/w1?v.label.platform=im910`, settle: 'board-widget-view' })
    // the widget page framed: no way back inside an iframe
    await shoot(`11-widget-framed-1440-${theme}`, {
      theme, path: `/projects/mobile/dashboards/${board}`, settle: 'board-filter-bar',
      before: async (page) => {
        await page.setContent(`<body style="margin:0"><iframe src="${BASE}/projects/mobile/dashboards/${board}/widgets/w1?theme=${theme}" style="width:100vw;height:100vh;border:0" title="widget embed"></iframe></body>`)
        await page.waitForTimeout(1500)
      },
    })
    // edit mode: one name per tile
    await shoot(`11-edit-1440-${theme}`, { theme, path: `/projects/mobile/dashboards/${board}/edit`, settle: 'dashboard-grid' })
  }

  // the picker under its trigger at 1024 and 1440 (the Test runs list's grouping)
  for (const [w, h, tag] of [[1024, 800, '1024'], [1440, 900, '1440']]) {
    await shoot(`11-picker-${tag}-light`, {
      theme: 'light', width: w, height: h, path: `/projects/demo/testruns?group_by=verdict`, settle: 'runs-view-cards',
      before: async (page) => {
        // the level chip's own picker trigger (TorGroupLevels: `group-by-0`)
        await page.getByTestId('group-by-0').click()
        await page.waitForTimeout(500)
      },
    })
  }

  // Manage at 1440: the action at the right edge, the plus glyphs
  // (the UI review's F-2: the route is NESTED — …/dashboards/manage; the
  // old …/dashboards-manage path 404s into the nothing-here page)
  await shoot('11-manage-1440-light', { theme: 'light', path: '/projects/demo/dashboards/manage', settle: 'dashboards-manage' })

  // the empty landing: the picker three across in its 920px frame (a
  // scratch project, deleted after — the F-4 cleanup, the build has no
  // project DELETE endpoint)
  const proj = await fetch(`${BASE}/api/v1/projects`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name: 'idb2-empty-' + Date.now().toString(36) }) }).then((r) => r.json()).catch(() => null)
  const projId = proj?.data?.id ?? proj?.id
  if (projId) {
    SCRATCH_IDS.push(projId)
    await shoot('11-landing-empty-1440-light', { theme: 'light', path: `/projects/${projId}/dashboards`, settle: 'dashboard-template-picker' })
  }
} finally {
  if (o3BoardId) {
    const gone = await fetch(`${BASE}/api/v1/projects/demo/dashboards/${o3BoardId}`, { method: 'DELETE' }).then((r) => `${r.status}`).catch((e) => `ERR ${e?.message ?? e}`)
    console.log(`o3 board cleaned: ${o3BoardId} (${gone})`)
  }
  await deleteScratchProjects()
  await browser.close()
}
console.log(`DONE: ${n} sheets -> ${OUT}`)
