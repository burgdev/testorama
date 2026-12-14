/**
 * THE AUDIT COMPOSITOR (openspec add-frontend-audit — the owner's
 * composite step for the sonnet review loop)
 *
 * The owner's directive, verbatim: "Run all screenshot by sonnet.
 * Maybe combine screenshots into one (e.g. light and dark)".
 *
 * Composites an EXISTING sweep run's cells (no browser pass over the
 * app, no server needed — pure file:// image grids re-shot through
 * Playwright, the zero-new-deps path: sharp is not in web/node_modules
 * and the dependency-free alternative is this grid page screenshot).
 *
 * THE COMPOSITE SHAPE — one image per GROUP, per the directive:
 *   columns = themes (light | dark side-by-side — the owner's example)
 *   rows    = viewports ascending (390 / 820 / 1440 — every posture
 *             of the surface in ONE image)
 * Groups key on the sweep's own id grammar (id = <kind>-<key>-<theme>-<w>):
 *   base-<route>          the route's 6 cells (3 widths × 2 themes)
 *   styleguide-<section>  the styleguide section cells
 *   open-<trigger-key>    one composite PER TRIGGER (not per route —
 *                         one route owns many triggers; keying on the
 *                         route would merge distinct dropdowns)
 *   role/state/scale/     same 3×2 grammar, keyed on their route-ish
 *   focus/hover           ids (focus/hover are single-width by design:
 *                         focus at 390, hover at desktop widths only)
 * Every cell carries a caption (route · width · theme + the run id);
 * ragged row widths are honest — cells render at NATURAL size, never
 * scaled (the sonnet reviewer must read the pixels).
 *
 * OUTPUT (.review/screens/composites-<run>/, the evidence law):
 *   <kind>-<key>.png            the composites
 *   composites-manifest.json    every composite → its source cells +
 *                               the measurements slice (scrollGate,
 *                               minFont, smallInteractive count, axe
 *                               contrast violations, panelWidthRatio,
 *                               axeSkipped) — 100% mapping or the run
 *                               FAILS; skipped cells are listed with
 *                               reasons, never dropped silently
 *   INDEX.md                    the sonnet reviewers' entry point:
 *                               every composite with its route and
 *                               measurements summary
 *
 * The check: exits NON-ZERO when (a) any manifest cell cannot be
 * mapped (missing PNG on disk), or (b) zero composites were written.
 * Measurements are DATA (the sweep's law) — they never fail the run.
 *
 * Usage: node scripts/screenshot-composite.mjs [--run <id>]   (default:
 *        the newest .review/screens/* run with a manifest.json)
 *        [--filter substr] [--kind base|styleguide|open|...]
 *        [--limit N] (dev) [--plan] (groups + coverage, no browser)
 * Playwright resolves from web/node_modules; run from anywhere.
 */
import { chromium } from '../web/node_modules/@playwright/test/index.mjs'
import { existsSync, readFileSync, writeFileSync, mkdirSync, readdirSync, mkdtempSync, rmSync } from 'node:fs'
import { join, dirname, resolve, relative } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { tmpdir } from 'node:os'

const HERE = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(HERE, '..')
const SCREENS = join(ROOT, '.review', 'screens')
const REL = (p) => relative(ROOT, p)

// ── CLI ─────────────────────────────────────────────────────────────
const argv = process.argv.slice(2)
const arg = (name, dflt) => {
  const i = argv.indexOf(`--${name}`)
  return i >= 0 && i + 1 < argv.length ? argv[i + 1] : dflt
}
const has = (name) => argv.includes(`--${name}`)
const FILTER = arg('filter', '')
const KIND = arg('kind', '')
const LIMIT = has('limit') ? parseInt(arg('limit', '0'), 10) || 0 : 0
const PLAN = has('plan')
const RUN_ID = arg('run', '')

const KIND_ORDER = ['base', 'styleguide', 'open', 'role', 'state', 'scale', 'focus', 'hover']
const THEME_ORDER = ['light', 'dark']
const DIRECTIVE = 'Run all screenshot by sonnet. Maybe combine screenshots into one (e.g. light and dark)'

const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]))
const themeRank = (t) => { const i = THEME_ORDER.indexOf(t); return i < 0 ? THEME_ORDER.length : i }
const kindRank = (k) => { const i = KIND_ORDER.indexOf(k); return i < 0 ? KIND_ORDER.length : i }

const die = (msg) => { console.error(`composite: ${msg}`); process.exit(1) }

// ── locate the source run ───────────────────────────────────────────
function findRunDir() {
  if (RUN_ID) {
    const d = join(SCREENS, RUN_ID)
    if (!existsSync(join(d, 'manifest.json'))) die(`run ${RUN_ID} has no manifest.json (looked in ${REL(d)})`)
    return d
  }
  const cands = readdirSync(SCREENS)
    .filter((n) => existsSync(join(SCREENS, n, 'manifest.json')))
    .map((n) => join(SCREENS, n))
    .sort((a, b) => b.localeCompare(a))
  if (!cands.length) die(`no run with a manifest.json under ${REL(SCREENS)} — pass --run <id>`)
  return cands[0]
}

// ── grouping: the sweep's id grammar is the group key ───────────────
function groupOf(cell) {
  // id = <kind>-<key>-<theme>-<viewport>; the key may contain anything
  // (trigger keys sanitize '/'→'_' and '@'→'~')
  let key = String(cell.id ?? '')
  key = key.replace(new RegExp(`-${cell.theme}-${cell.viewport}$`), '')
  key = key.replace(new RegExp(`^${cell.kind}-`), '')
  return { id: `${cell.kind}-${key}`, kind: cell.kind, key }
}

// ── measurements slice (the review loop's compact view) ─────────────
function sliceOf(cell) {
  const m = cell.measurements ?? {}
  const s = {
    scrollGate: m.scrollGate ?? null,
    scrollWidth: m.scrollWidth ?? null,
    viewportWidth: m.viewportWidth ?? null,
    minFontPx: m.minFontPx ?? null,
    smallInteractiveCount: Array.isArray(m.smallInteractive) ? m.smallInteractive.length : null,
    axeContrastViolations: m.axeColorContrast?.violations ?? null,
  }
  if (m.panelWidthRatio != null) s.panelWidthRatio = m.panelWidthRatio
  if (m.axeSkipped) s.axeSkipped = m.axeSkipped
  return s
}

// ── layout: columns = themes, rows = viewports ──────────────────────
function layoutRows(cells) {
  const vps = [...new Set(cells.map((c) => c.viewport))].sort((a, b) => a - b)
  return vps.map((v) => ({
    viewport: v,
    cells: cells
      .filter((c) => c.viewport === v)
      .sort((a, b) => themeRank(a.theme) - themeRank(b.theme) || String(a.id).localeCompare(String(b.id))),
  }))
}

// ── the composite page (natural size, labeled per cell) ─────────────
function compositeHtml(group, runId, runDir) {
  const rows = layoutRows(group.cells)
  const first = group.cells[0]
  const sub = first?.path ? esc(first.path) : ''
  const rowHtml = rows
    .map(
      (row) => `
  <div class="rowbar"><span>WIDTH ${row.viewport}px</span><span>run ${esc(runId)}</span></div>
  <div class="row">${row.cells
    .map(
      (c) => `
    <figure>
      <div class="cap"><span class="l"><i class="chip ${esc(c.theme)}"></i>${esc(group.key)} · ${esc(c.theme)} · ${row.viewport}</span><span class="r">${esc(c.id)}</span></div>
      <img src="${pathToFileURL(join(runDir, c.file)).href}" alt="${esc(c.id)}">
    </figure>`,
    )
    .join('')}
  </div>`,
    )
    .join('')
  return `<!doctype html><html><head><meta charset="utf-8"><style>
    * { box-sizing: border-box }
    body { margin: 0; background: #14171a; color: #d7dde3; font: 12px/1.45 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace }
    .hdr { display: flex; justify-content: space-between; align-items: baseline; gap: 24px; padding: 12px 14px; background: #1d2126; border-bottom: 1px solid #2a2f36 }
    .hdr .t { font-size: 15px; font-weight: 700; letter-spacing: .02em }
    .hdr .t .k { color: #8fa3b3; font-weight: 400 }
    .hdr .s { color: #7d8b97 }
    .rowbar { display: flex; justify-content: space-between; padding: 5px 14px; background: #23282e; color: #9fb0bd; letter-spacing: .08em; border-top: 1px solid #2a2f36 }
    .row { display: flex; align-items: flex-start; gap: 12px; padding: 12px 14px }
    figure { margin: 0; width: fit-content }
    .cap { display: flex; justify-content: space-between; gap: 16px; padding: 4px 8px; background: #22272d; border: 1px solid #2a2f36; border-bottom: 0; overflow-wrap: anywhere }
    .cap .l { color: #e8eef3; font-weight: 600 }
    .cap .r { color: #7d8b97 }
    .chip { display: inline-block; width: 10px; height: 10px; border-radius: 2px; margin-right: 7px; vertical-align: -1px; border: 1px solid #454c54 }
    .chip.light { background: #f5f7f8 } .chip.dark { background: #101418 }
    img { display: block; border: 1px solid #2a2f36 }
  </style></head><body>
  <div class="hdr"><span class="t"><span class="k">${esc(group.kind)}</span> ${esc(group.key)}${sub ? ` <span class="s">${sub}</span>` : ''}</span><span class="s">run ${esc(runId)} · ${group.cells.length} cell${group.cells.length === 1 ? '' : 's'}</span></div>${rowHtml}
  </body></html>`
}

// ── load the run ────────────────────────────────────────────────────
const runDir = findRunDir()
let manifest
try {
  manifest = JSON.parse(readFileSync(join(runDir, 'manifest.json'), 'utf8'))
} catch (e) {
  die(`cannot parse ${REL(join(runDir, 'manifest.json'))} — ${e.message}`)
}
const runId = manifest.run?.id ?? dirname(runDir)
const cells = manifest.cells ?? []
if (!cells.length) die(`run ${runId} records no cells`)

// ── group + coverage accounting ─────────────────────────────────────
const groups = new Map()
const skipped = []
const mapped = []
for (const cell of cells) {
  if (!cell.file || !existsSync(join(runDir, cell.file))) {
    skipped.push({ cellId: cell.id, file: cell.file ?? null, reason: cell.file ? 'PNG missing on disk' : 'cell records no file' })
    continue
  }
  const g = groupOf(cell)
  if (!groups.has(g.id)) groups.set(g.id, { ...g, cells: [], route: cell.route ?? g.key, path: cell.path ?? null })
  groups.get(g.id).cells.push(cell)
  mapped.push(cell)
}

// orphan PNGs (on disk, not in any cell record) — informational
const cellFiles = new Set(cells.map((c) => c.file))
const orphans = readdirSync(runDir).filter((n) => n.endsWith('.png') && !cellFiles.has(n))

let selected = [...groups.values()].sort(
  (a, b) => kindRank(a.kind) - kindRank(b.kind) || a.key.localeCompare(b.key),
)
if (KIND) selected = selected.filter((g) => g.kind === KIND)
if (FILTER) selected = selected.filter((g) => g.id.includes(FILTER))
if (LIMIT > 0) selected = selected.slice(0, LIMIT)

// ── plan: groups + coverage, no browser ─────────────────────────────
if (PLAN) {
  console.log(`run ${runId} (${REL(runDir)}) — ${cells.length} cells, ${groups.size} groups, coverage ${mapped.length}/${cells.length}`)
  for (const g of selected) {
    const rows = layoutRows(g.cells).map((r) => `${r.viewport}×${r.cells.length}`).join(' ')
    console.log(`  ${g.id.padEnd(52)} ${String(g.cells.length).padStart(2)} cells  rows[${rows}]${g.path ? `  ${g.path}` : ''}`)
  }
  if (skipped.length) { console.log(`  SKIPPED (${skipped.length}):`); for (const s of skipped) console.log(`    ${s.cellId} — ${s.reason}`) }
  if (orphans.length) console.log(`  orphans on disk (not in manifest): ${orphans.join(', ')}`)
  process.exit(skipped.length ? 1 : 0)
}

// ── shoot the composites (one browser, one pass) ────────────────────
const outDir = join(SCREENS, `composites-${runId}`)
mkdirSync(outDir, { recursive: true })

const t0 = Date.now()
const browser = await chromium.launch()
const page = await browser.newPage({ viewport: { width: 1200, height: 800 } })
const tmpHtmlDir = mkdtempSync(join(tmpdir(), 'audit-composite-'))
const records = []
for (const g of selected) {
  const file = `${g.id}.png`
  const html = compositeHtml(g, runId, runDir)
  // setContent lands on about:blank, from which Chromium BLOCKS file://
  // subresources — the grid page must itself be a file:// document
  const htmlPath = join(tmpHtmlDir, `${g.id}.html`)
  writeFileSync(htmlPath, html)
  await page.goto(pathToFileURL(htmlPath).href, { waitUntil: 'load' })
  await page.evaluate(() => Promise.all(Array.from(document.images).map((i) => i.decode().catch(() => {}))))
  // scrollWidth is floored at the CURRENT viewport width — shrink to a
  // probe width first so the measurement is content-driven, never the
  // ratchet of the previous composite (else every sheet inherits the
  // widest one's width)
  await page.setViewportSize({ width: 360, height: 800 })
  const w = await page.evaluate(() => Math.ceil(document.documentElement.scrollWidth))
  await page.setViewportSize({ width: Math.max(w, 360), height: 800 })
  await page.screenshot({ path: join(outDir, file), fullPage: true })
  records.push({
    id: g.id,
    kind: g.kind,
    key: g.key,
    route: g.route,
    path: g.path,
    file,
    columns: [...new Set(g.cells.map((c) => c.theme))].sort((a, b) => themeRank(a) - themeRank(b)),
    rows: layoutRows(g.cells).map((r) => r.viewport),
    cells: g.cells.map((c) => ({ id: c.id, theme: c.theme, viewport: c.viewport, file: c.file, measurements: sliceOf(c) })),
  })
  process.stdout.write(`\r  composite ${records.length}/${selected.length} — ${g.id}${' '.repeat(Math.max(0, 48 - g.id.length))}`)
}
rmSync(tmpHtmlDir, { recursive: true, force: true })
await browser.close()
console.log(`\n  shot ${records.length} composite(s) in ${((Date.now() - t0) / 1000).toFixed(1)}s → ${REL(outDir)}`)

// ── the composite manifest (100% mapping or fail) ───────────────────
const outManifest = {
  generator: 'scripts/screenshot-composite.mjs',
  generatedAt: new Date().toISOString(),
  directive: DIRECTIVE,
  sourceRun: {
    id: runId,
    dir: REL(runDir),
    manifestCells: cells.length,
    startedAt: manifest.run?.startedAt ?? null,
    finishedAt: manifest.run?.finishedAt ?? null,
    base: manifest.run?.base ?? null,
  },
  layout: {
    engine: 'playwright chromium — file:// image grid re-shot at natural size (zero new deps; sharp absent from web/node_modules)',
    columns: 'theme — light | dark side-by-side (the owner\'s example)',
    rows: 'viewport ascending — 390 / 820 / 1440 (every posture in one image)',
    caption: 'route · theme · width + cell id, per cell; run id in the header and row bars',
  },
  totals: {
    composites: records.length,
    cellsMapped: mapped.length,
    cellsTotal: cells.length,
    coverage: cells.length ? mapped.length / cells.length : 0,
    skipped,
    orphansOnDisk: orphans,
  },
  composites: records,
}
writeFileSync(join(outDir, 'composites-manifest.json'), JSON.stringify(outManifest, null, 2))

// ── INDEX.md — the sonnet reviewers' entry point ────────────────────
const flag = (b, s) => (b ? s : '')
const kindSections = KIND_ORDER
  .map((kind) => {
    const rs = records.filter((r) => r.kind === kind)
    if (!rs.length) return ''
    const head = `## ${kind} (${rs.length})`
    const rows = rs
      .map((r) => {
        const scrollFails = r.cells.filter((c) => c.measurements.scrollGate && c.measurements.scrollGate !== 'pass').length
        const contrast = r.cells.reduce((n, c) => n + (c.measurements.axeContrastViolations ?? 0), 0)
        const fonts = r.cells.map((c) => c.measurements.minFontPx).filter((v) => v != null)
        const minFont = fonts.length ? Math.min(...fonts) : null
        const touch = r.cells.filter((c) => c.viewport === 390 && (c.measurements.smallInteractiveCount ?? 0) > 0).length
        const notes = [
          flag(scrollFails, `⚠ scroll ${scrollFails}`),
          flag(contrast > 0, `⚠ contrast ${contrast}`),
          flag(minFont != null && minFont < 12, `⚠ font ${minFont}px`),
          flag(touch > 0, `touch ${touch}@390`),
        ].filter(Boolean).join(' · ')
        return `| [${r.id}](./${r.file}) | ${esc(r.route)}${r.path ? ` \`${esc(r.path)}\`` : ''} | ${r.cells.length} | ${notes || '—'} |`
      })
      .join('\n')
    return `${head}\n\n| composite | route | cells | measurements |\n| --- | --- | --- | --- |\n${rows}\n`
  })
  .filter(Boolean)
  .join('\n')

const index = `# Composites — audit run ${runId}

The sonnet review loop's entry point (the owner's composite step:
"${DIRECTIVE}"). One image per group: **light | dark side-by-side as
columns, the widths 390/820/1440 as rows** — every posture of the
surface in one image, cells at natural size, each labeled
\`route · theme · width\` + cell id (the full cell record, with every
measurement, lives in the run's \`manifest.json\`; the composite →
cells mapping with the measurements slice lives in
\`composites-manifest.json\`).

- source run: \`${REL(runDir)}\` (${cells.length} cells, ${manifest.run?.base ?? 'base unknown'})
- composites: **${records.length}** — coverage **${mapped.length}/${cells.length}** (${(outManifest.totals.coverage * 100).toFixed(1)}%)${skipped.length ? ` — SKIPPED ${skipped.length} (see below)` : ' — nothing dropped'}
- ⚠ scroll = cells whose scrollGate failed (L11) · ⚠ contrast = axe color-contrast violations (L7) · ⚠ font = min font below 12px (L13) · touch = 390 cells with sub-44px interactive boxes (L14)
${skipped.length ? `\n## Skipped cells (with reasons — never dropped silently)\n\n${skipped.map((s) => `- ${s.cellId} — ${s.reason}`).join('\n')}\n` : ''}${orphans.length ? `\n> orphans on disk (PNGs not in the manifest's cells — informational): ${orphans.join(', ')}\n` : ''}
${kindSections}
`
writeFileSync(join(outDir, 'INDEX.md'), index)

// ── the check ───────────────────────────────────────────────────────
console.log(`  INDEX.md + composites-manifest.json written (${records.length} composites, coverage ${(outManifest.totals.coverage * 100).toFixed(1)}%)`)
if (skipped.length) {
  console.error(`composite: ${skipped.length} cell(s) could not be mapped:`)
  for (const s of skipped) console.error(`  ${s.cellId} — ${s.reason}`)
  process.exit(1)
}
if (!records.length) die('zero composites written (check --filter/--kind)')
