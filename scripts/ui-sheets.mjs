// ui-sheets.mjs: the cross-surface sheets of a sweep run
// (add-ui-page-anatomy task 1.8; carried in from the owner's uncommitted
// _work/ script of 2026-11-29, so every lane's clone regenerates the
// sheets from its own run: the owner's order was that the pages of one
// kind must look the same, compared on screenshots).
//
// The sweep's own compositor groups PER ROUTE; the question here is the
// opposite grouping: pages of one KIND in one row, the same viewport and
// theme, so that a slot's position, size and style can be compared
// neighbour to neighbour. Thirteen groups (THE GROUPS below: list-1 to
// list-4, detail-1 to detail-3, board-1 and board-2, settings-1 and
// settings-2, shell-1 and shell-2), each at light and dark and 390, 820
// and 1440. Zero new deps: a file:// grid re-shot through Playwright, the
// compositor's own trick.
//
// Usage: node scripts/ui-sheets.mjs <run-id> [theme,theme] [width,width]
//        (or: just audit-sheets <run-id> [themes] [widths])
// Reads:  .review/screens/<run-id>/ (the run's cells and its manifest.json)
// Writes: .review/sheets-<run-id>/<group>-<theme>-<width>.png, one sheet
//         per group, theme and width, and sheets-manifest.json beside them:
//         the cell mapping (which cell file sits in which sheet) and each
//         sheet's size, the diffable record of a run's sheets (two runs of
//         the same cells on one tree differ in nothing: compare the
//         manifests, never the PNG bytes). A group whose run lacks a cell
//         skips with a line and is recorded under `skipped`, never a
//         silent gap.
//
// THE TWO CELLS THE AUDIT ASKED THE SWEEPS TO ADD (add-ui-page-anatomy
// design 7, the lanes' table): each is shot by its lane's sweep and joins
// a group when that lane's report says which, never by a guess here, so
// the thirteen groups reproduce the before run (`ui-consistency-1`) cell
// for cell:
//   - the dashboards landing with NO board (`dashboards` when the project
//     has none): a STATE cell the sweep does not shoot today; lane C's run
//     adds it, recorded;
//   - the compare entry cell (`compare-entry`): in no sheet at the before;
//     lane D's run adds it, recorded.
//
// ON DEMAND, NEVER A GATE (the sweep's own law): no lane gate, check or
// release flow waits on it.
import { chromium } from '../web/node_modules/@playwright/test/index.mjs'
import { existsSync, mkdirSync, readFileSync, unlinkSync, writeFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')

// THE GROUPS: by page kind (the advisor's archetypes), the routes named as
// the sweep's base cells name them (base-<route>-<theme>-<w>.png). Two
// cells per row at 820 and up, four at the phone width. THE ORDER IS THE
// SHEETS' ORDER and the manifest's: append at the end, never reorder.
export const GROUPS = Object.freeze([
  { kind: 'LIST', name: 'list-1', routes: ['testruns', 'cases'] },
  { kind: 'LIST', name: 'list-2', routes: ['defects', 'milestones'] },
  { kind: 'LIST', name: 'list-3', routes: ['projects', 'dashboards'] },
  { kind: 'LIST', name: 'list-4', routes: ['storage', 'compare-history'] },
  { kind: 'DETAIL', name: 'detail-1', routes: ['report', 'case-detail'] },
  { kind: 'DETAIL', name: 'detail-2', routes: ['defect-detail', 'compare'] },
  { kind: 'DETAIL', name: 'detail-3', routes: ['board-edit', 'report-compare'] },
  { kind: 'BOARD', name: 'board-1', routes: ['dashboards', 'board'] },
  { kind: 'BOARD', name: 'board-2', routes: ['case-metrics', 'compare-matrix'] },
  { kind: 'SETTINGS', name: 'settings-1', routes: ['settings-project-general', 'settings-global-general'] },
  { kind: 'SETTINGS', name: 'settings-2', routes: ['preferences', 'preferences-defaults'] },
  { kind: 'SHELL', name: 'shell-1', routes: ['landing', 'project-home'] },
  { kind: 'SHELL', name: 'shell-2', routes: ['login', 'space'] },
])

// THE LAYOUT of a sheet (the sheet's own chrome: literals on purpose, it is
// evidence, not product UI, and binds no token), the carried script's
// arithmetic unchanged so a run regenerates the before run's sheets in
// the same layout. A cell is the sweep's viewport shot, set at its natural
// width with a caption strip above it; the sweep's cells are 1440x900,
// 820x1180 and 390x844, so CELL_H (the desktop cell) is the ROW BASE the
// viewport is derived from, not a sheet's real height: a taller cell grows
// its row in the render, and the written file's own size is what the
// manifest records (`size`, read back from the PNG; `viewport` is the
// computed number the page was set to).
export const LAYOUT = Object.freeze({
  GAP: 24, // between cells, and between rows
  CAPTION_H: 34, // the caption strip's line height
  PAD: 16, // the sheet's own padding
  CELL_H: 900, // the row base: the sweep's desktop cell height
  MAX_VIEWPORT_H: 16000, // the browser's viewport ceiling for one sheet
})

/** cells per row at a viewport width: two from 700 up, four at the phone width */
export const perRow = (w) => (w >= 700 ? 2 : 4)

/** a PNG's pixel size from its IHDR chunk: the signature is 8 bytes, the
 *  chunk's length and type 8 more, then width and height as big-endian words */
export const pngSize = (file) => {
  const b = readFileSync(file)
  if (b.toString('latin1', 1, 4) !== 'PNG') throw new Error(`not a PNG: ${file}`)
  return [b.readUInt32BE(16), b.readUInt32BE(20)]
}

const DEFAULT_RUN = 'ui-consistency-1'
const DEFAULT_THEMES = 'light,dark'
const DEFAULT_WIDTHS = '1440,820,390'

const runId = process.argv[2] || DEFAULT_RUN
const themes = (process.argv[3] || DEFAULT_THEMES).split(',')
const widths = (process.argv[4] || DEFAULT_WIDTHS).split(',').map(Number)
const RUN = join(ROOT, '.review/screens', runId)
const OUT = join(ROOT, '.review/sheets-' + runId)
const MANIFEST = join(RUN, 'manifest.json')

if (!existsSync(MANIFEST)) {
  console.error(`ui-sheets: no run at ${RUN} (its manifest.json is missing): run the sweep first (just audit-frontend --run ${runId}), or pass the run id`)
  process.exit(1)
}
mkdirSync(OUT, { recursive: true })

const manifest = JSON.parse(readFileSync(MANIFEST, 'utf8'))
/** a base cell's file inside the run: the manifest's `file` when it has one, else the cell id */
const cellFile = (id) => {
  const c = (manifest.cells || []).find((x) => x.id === id)
  return c && c.file ? c.file : id + '.png'
}
const cellId = (route, theme, w) => `base-${route}-${theme}-${w}`

const { GAP, CAPTION_H, PAD, CELL_H, MAX_VIEWPORT_H } = LAYOUT
const ROW_H = CELL_H + CAPTION_H + GAP

// the sheet's chrome, verbatim from the carried script: the caption's type
// and the figure frame are the sheet's own, so two runs compose alike
const figure = (file, alt, w) =>
  `<figure style="margin:0"><figcaption style="font:600 15px/${CAPTION_H}px system-ui,sans-serif;color:#ccc;background:#1b1b1b;padding:0 8px">${alt}</figcaption><img src="${pathToFileURL(file).href}" width="${w}" style="display:block;border:1px solid #444"></figure>`

const browser = await chromium.launch()
const ctx = await browser.newContext({ deviceScaleFactor: 1 })
const page = await ctx.newPage()
const sheets = []
const skipped = []
for (const theme of themes) {
  for (const w of widths) {
    for (const g of GROUPS) {
      const cells = g.routes.map((r) => ({ id: cellId(r, theme, w), route: r, file: cellFile(cellId(r, theme, w)) }))
      const files = cells.map((c) => join(RUN, c.file))
      if (!files.every(existsSync)) {
        console.log(`skip ${g.name} ${theme} ${w}: a cell is missing`)
        skipped.push({ group: g.name, kind: g.kind, theme, width: w, missing: cells.filter((c) => !existsSync(join(RUN, c.file))).map((c) => c.file) })
        continue
      }
      const n = perRow(w)
      const rows = []
      for (let i = 0; i < files.length; i += n) rows.push(files.slice(i, i + n))
      const rowW = (row) => PAD + row.length * (w + GAP) - GAP + PAD
      const totalW = Math.max(...rows.map(rowW))
      const totalH = PAD + rows.length * ROW_H - GAP + PAD
      const html = `<body style="margin:0;background:#0b0b0b">${rows
        .map((row) => `<div style="display:flex;gap:${GAP}px;padding:${PAD}px ${PAD}px 0">${row
          .map((f) => figure(f, `${g.kind} ${g.routes[files.indexOf(f)]} · ${theme} · ${w} · ${runId}`, w))
          .join('')}</div>`)
        .join('')}</body>`
      const tmp = join(OUT, `.${g.name}-${theme}-${w}.html`)
      writeFileSync(tmp, html)
      await page.setViewportSize({ width: totalW, height: Math.min(totalH, MAX_VIEWPORT_H) })
      await page.goto(pathToFileURL(tmp).href)
      await page.waitForLoadState('load')
      const out = join(OUT, `${g.name}-${theme}-${w}.png`)
      await page.screenshot({ path: out, fullPage: true })
      unlinkSync(tmp)
      sheets.push({
        file: `${g.name}-${theme}-${w}.png`,
        group: g.name,
        kind: g.kind,
        theme,
        width: w,
        perRow: n,
        size: pngSize(out),
        viewport: [totalW, Math.min(totalH, MAX_VIEWPORT_H)],
        cells: cells.map((c) => ({ id: c.id, file: c.file })),
      })
      console.log(`sheet ${g.name} ${theme} ${w}: ${totalW}x${totalH}`)
    }
  }
}
await browser.close()

const sheetsManifest = {
  script: 'scripts/ui-sheets.mjs',
  run: runId,
  themes,
  widths,
  layout: { ...LAYOUT, rowHeight: ROW_H },
  groups: GROUPS.map((g) => ({ ...g, routes: [...g.routes] })),
  sheets,
  skipped,
}
writeFileSync(join(OUT, 'sheets-manifest.json'), JSON.stringify(sheetsManifest, null, 2) + '\n')
console.log(`wrote ${sheets.length} sheets to ${OUT} (${skipped.length} skipped; the manifest: ${join(OUT, 'sheets-manifest.json')})`)
