#!/usr/bin/env node
/**
 * docs-screenshots.mjs — the docs screenshot pipeline (openspec
 * add-doc-screenshots, add-docs-screenshots-ci).
 *
 * Every user-facing guide page carries screenshot pairs (light + dark)
 * of the running product. The pairs are COMMITTED under
 * docs-site/static/screenshots/ with STABLE idempotent names, captured
 * from a scratch demo the recipe builds and seeds (just docs screenshots:
 * the web and the binary from the tree under review, a fresh state
 * directory, a free port — the owner's .demo/ is never read); the pages
 * render them through the <Shot/> component, which reads the generated
 * registry (docs-site/src/generated/shots.json — real where the PNGs
 * exist, the committed placeholder pair elsewhere), so `just docs build`
 * stays strict-clean on a fresh clone without captures.
 *
 * THE SHOT TABLE IS DATA (design R5): scripts/docs-shots.table.json —
 * the kinds, the entity each needs, the path template, the ready
 * selector and the clicks — read here (both modes) and by the static
 * pin (cmd/devtool/docs_shots_test.go). A kind the table no longer names
 * owns no pair: every <kind>-{light,dark}.png outside the table is
 * removed before anything is written (R15).
 *
 * THE MANIFEST IS PER KIND (R7): each kind carries captured | failed |
 * skipped | old | placeholder with its own date, commit and last error;
 * the previous pair of a failed or skipped kind keeps ITS date. The
 * manifest also carries webHash — the content address of the web's
 * source and build inputs (git ls-tree -r HEAD -- <webPaths>, sha256) —
 * which needs no history and reads the same on a shallow checkout; the
 * date compare is retired (a shallow checkout reports its boundary commit
 * as the last change under any path).
 *
 * THE GATE (R13): the capture exits non-zero when any kind is not
 * captured — the verdict is a function of the manifest alone (`--gate
 * <manifest.json>` runs the same function on a file), so the workflow
 * reds on a drifted selector or a missing entity and never publishes a
 * partial refresh.
 *
 * Theme law (the sweep's B1A-01 lesson): BOTH localStorage keys are set
 * per context — 'theme' and 'testorama.theme'.
 *
 * Usage:
 *   node scripts/docs-screenshots.mjs [base]   capture + registry
 *                                           (default base: the demo,
 *                                            http://127.0.0.1:8670)
 *   node scripts/docs-screenshots.mjs --ensure
 *                                           registry only, no browser:
 *                                           real marks where the PNGs
 *                                           exist AND the manifest gives
 *                                           the kind a pair (captured
 *                                           now or earlier, or kept
 *                                           through a failed attempt),
 *                                           placeholders elsewhere, + the
 *                                           freshness meta (runs as a
 *                                           docs-build dependency)
 *   node scripts/docs-screenshots.mjs --gate <manifest.json>
 *                                           exit 1 iff any kind is not
 *                                           captured (the pin's seam)
 *   node scripts/docs-screenshots.mjs --pr-body
 *                                           the per-kind table (Markdown)
 *                                           from the manifest on disk
 *   node scripts/docs-screenshots.mjs --red-lines
 *                                           the failed and skipped kinds
 *
 * Environment overrides (the pin's fixtures; unset in every recipe):
 *   DOCS_SHOTS_DIR      the screenshots directory (default
 *                       docs-site/static/screenshots)
 *   DOCS_SHOTS_REG_DIR  the generated registry's directory (default
 *                       docs-site/src/generated)
 *   DOCS_SHOTS_REPO     the git root the content address and the commit
 *                       are read from (default the repository)
 *
 * Playwright resolves from web/node_modules (the screenshot-sweep
 * import pattern); the capture branch imports it lazily so --ensure,
 * --gate, --pr-body and --red-lines never need a browser.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readdirSync, readFileSync, unlinkSync, writeFileSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import table from './docs-shots.table.json' with { type: 'json' }

const REPO = process.env.DOCS_SHOTS_REPO ?? join(dirname(fileURLToPath(import.meta.url)), '..')
const OUT_DIR = process.env.DOCS_SHOTS_DIR ?? join(REPO, 'docs-site', 'static', 'screenshots')
// the generated capture registry + freshness meta (the <Shot/> and
// <FreshnessNote/> components' data)
const REG_DIR = process.env.DOCS_SHOTS_REG_DIR ?? join(REPO, 'docs-site', 'src', 'generated')

const KINDS = table.kinds
const THEMES = ['light', 'dark']
const VIEWPORT = table.viewport ?? { width: 1440, height: 900 }
const WEB_PATHS = table.webPaths
const MANIFEST = join(OUT_DIR, 'manifest.json')

// ── git: the commit and the content address (no history needed) ──
function git(args, cwd = REPO) {
  try {
    return execFileSync('git', args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim()
  } catch {
    return null
  }
}

/** the web's content address: sha256 over the tree listing of the keyed paths */
function webHash(cwd = REPO) {
  const listing = git(['ls-tree', '-r', 'HEAD', '--', ...WEB_PATHS], cwd)
  if (listing === null) return null
  return createHash('sha256').update(listing + '\n').digest('hex')
}

function gitCommit(cwd = REPO) {
  return git(['rev-parse', 'HEAD'], cwd)
}

// ── discovery: nothing pinned, everything read from the live demo ──
async function api(base, path) {
  try {
    const res = await fetch(base + path, { headers: { accept: 'application/json' } })
    if (!res.ok) return null
    return (await res.json()).data ?? null
  } catch {
    return null
  }
}

async function discover(base) {
  const ctx = {
    demo: '/spaces/testing/projects/demo',
    space: null,
    run: null,
    runBase: null,
    case: null,
    defect: null,
    board: null,
    largePath: null,
    largeRun: null,
  }

  // the demo space: 'testing' when present, else the first space
  const spaces = await api(base, '/api/v1/admin/spaces')
  if (Array.isArray(spaces) && spaces.length > 0) {
    const slug = spaces.find((s) => (s.slug ?? s.name) === 'testing')?.slug ?? spaces[0].slug ?? spaces[0].name
    if (slug) ctx.space = slug
  }
  if (ctx.space) ctx.demo = `/spaces/${ctx.space}/projects/demo`

  // the report run: a finished run with a rich palette (failures +
  // passes beat a wall of green for docs); its compare base: the next
  // older run of similar shape
  const runs = (await api(base, '/api/v1/projects/demo/testruns?limit=50')) ?? []
  const score = (r) => {
    const c = r.counters ?? {}
    const palette = (c.failed > 0 ? 2 : 0) + (c.broken > 0 ? 1 : 0) + (c.skipped > 0 ? 1 : 0)
    return (r.lifecycle === 'finished' ? 4 : 0) + palette + Math.min(c.total ?? 0, 20) / 4
  }
  const ranked = [...runs].sort((a, b) => score(b) - score(a))
  const run = ranked[0]
  if (run && (run.counters?.total ?? 0) > 3) {
    ctx.run = run.id
    const older = ranked.filter((r) => r.id !== run.id && (r.counters?.total ?? 0) > 0)
    // the compare base: the run sharing the MOST CASES with the chosen one
    // (ties keep the palette order) — a base with no shared case renders an
    // empty change list and an empty base pane (the UI review's D2/D3: a
    // nightly was paired with an SDK lane); no shared case at all → no base
    const caseKeys = async (runId) => {
      const results = (await api(base, `/api/v1/projects/demo/testruns/${runId}/results?limit=500`)) ?? []
      return new Set(results.map((r) => r.caseId ?? r.stableKey ?? r.fullName ?? r.name))
    }
    const chosen = await caseKeys(run.id)
    let best = null
    for (const r of older) {
      const shared = await caseKeys(r.id)
      let n = 0
      for (const key of shared) if (chosen.has(key)) n++
      if (!best || n > best.shared) best = { id: r.id, shared: n }
    }
    ctx.runBase = best && best.shared > 0 ? best.id : null
  }

  // a case with the deepest history (prefer one currently failing)
  const cases = (await api(base, '/api/v1/projects/demo/testcases?limit=50')) ?? []
  ctx.case =
    [...cases].sort((a, b) => (b.runs ?? 0) - (a.runs ?? 0) || (a.currentStatus === 'failed' ? -1 : 1))[0]?.id ??
    null

  // the defect with the most occurrences
  const defects = (await api(base, '/api/v1/projects/demo/defects?limit=50')) ?? []
  ctx.defect = [...defects].sort((a, b) => (b.occurrences ?? 0) - (a.occurrences ?? 0))[0]?.id ?? null

  // a curated board: Trends first (the template the complete seed
  // instantiates), any populated board otherwise
  const boards = (await api(base, '/api/v1/projects/demo/dashboards')) ?? []
  ctx.board =
    (boards.find((b) => b.name === 'Trends' && (b.doc?.widgets?.length ?? 1) > 0) ??
      boards.find((b) => (b.doc?.widgets?.length ?? 0) > 0) ??
      boards[0])?.id ??
    null

  // the report at scale: the biggest finished run of 100+ results across
  // every project (the complete seed's generated suite, seed 42); its
  // project root is space-scoped like every project path (general = the
  // ungrouped segment), flat when no space exists
  const projects = (await api(base, '/api/v1/projects')) ?? []
  let best = null
  for (const p of projects) {
    if (!p?.id) continue
    const pruns = (await api(base, `/api/v1/projects/${encodeURIComponent(p.id)}/testruns?limit=20`)) ?? []
    for (const r of pruns) {
      const total = r.counters?.total ?? 0
      if (r.lifecycle === 'finished' && total >= 100 && (!best || total > best.total)) {
        best = { project: p.id, run: r.id, total }
      }
    }
  }
  if (best) {
    ctx.largeRun = best.run
    ctx.largePath = ctx.space ? `/spaces/general/projects/${best.project}` : `/projects/${best.project}`
  }

  return ctx
}

function renderPath(template, ctx) {
  return template.replace(/\{([a-zA-Z]+)\}/g, (m, key) => {
    if (ctx[key] === null || ctx[key] === undefined) throw new Error(`path template names an unknown entity: ${m}`)
    return ctx[key]
  })
}

// ── the table's law: a kind it no longer names owns no pair (R15) ──
function pruneOrphans() {
  if (!existsSync(OUT_DIR)) return []
  const named = new Set(KINDS.map((k) => k.name))
  const removed = []
  for (const file of readdirSync(OUT_DIR)) {
    const m = /^(.*)-(light|dark)\.png$/.exec(file)
    if (!m || named.has(m[1])) continue
    unlinkSync(join(OUT_DIR, file))
    removed.push(file)
  }
  return removed
}

// ── the manifest ──
function readManifest(dir = OUT_DIR) {
  try {
    return JSON.parse(readFileSync(join(dir, 'manifest.json'), 'utf8'))
  } catch {
    return null
  }
}

/**
 * The per-kind view of a manifest: v2 carries `kinds`; v1 (the single
 * date) reads as every kind `old` at its date. Unknown shapes read as
 * no manifest.
 */
function kindsOf(manifest) {
  if (!manifest || typeof manifest !== 'object') return null
  if (manifest.schema === 2 && manifest.kinds && typeof manifest.kinds === 'object') return manifest.kinds
  if (typeof manifest.capturedAt === 'string') {
    const kinds = {}
    for (const k of KINDS) {
      const shots = Array.isArray(manifest.shots) ? manifest.shots.filter((s) => s.name === k.name) : []
      const wasCaptured = shots.length === THEMES.length && shots.every((s) => s.status === 'captured')
      kinds[k.name] = {
        state: wasCaptured ? 'old' : 'placeholder',
        capturedAt: wasCaptured ? manifest.capturedAt : null,
        commit: wasCaptured ? (manifest.commit ?? null) : null,
      }
    }
    return kinds
  }
  return null
}

/** THE GATE (R13): green iff every kind the table names is `captured` */
function gateKinds(kinds) {
  const red = KINDS.filter((k) => kinds?.[k.name]?.state !== 'captured')
  return red.length === 0 ? 0 : 1
}

function gate(manifest) {
  return gateKinds(kindsOf(manifest))
}

// ── capture: both themes, stable names, the sweep's settling rules ──
async function capture(base) {
  const { chromium } = await import('../web/node_modules/@playwright/test/index.mjs')
  const ctx = await discover(base)
  console.log(
    `docs-shots: demo state — space=${ctx.space ?? 'none'} run=${ctx.run ?? 'none'} (base ${ctx.runBase ?? 'none'})` +
      ` case=${ctx.case ?? 'none'} defect=${ctx.defect ?? 'none'} board=${ctx.board ?? 'none'}` +
      ` large=${ctx.largeRun ?? 'none'} (${ctx.largePath ?? 'none'})`,
  )

  mkdirSync(OUT_DIR, { recursive: true })
  const removed = pruneOrphans()
  for (const file of removed) console.log(`docs-shots: ${file} REMOVED (its kind is not in the table)`)

  const previous = kindsOf(readManifest())
  const capturedAt = new Date().toISOString()
  const commit = gitCommit() ?? 'unknown'
  const kinds = {}
  for (const k of KINDS) {
    // a kind not reached by this run keeps its previous record as `old`
    const prev = previous?.[k.name]
    kinds[k.name] = {
      state: prev && prev.state !== 'placeholder' ? 'old' : 'placeholder',
      capturedAt: prev?.capturedAt ?? null,
      commit: prev?.commit ?? null,
    }
  }
  const manifest = { schema: 2, capturedAt, commit, webHash: webHash(), base, kinds, shots: [] }

  const browser = await chromium.launch()
  for (const theme of THEMES) {
    // one context PER theme (the init script is per-context — the
    // sweep's crash lesson); BOTH theme keys (B1A-01)
    const bc = await browser.newContext({ viewport: VIEWPORT })
    await bc.addInitScript(
      (t) => {
        localStorage.setItem('theme', t)
        localStorage.setItem('testorama.theme', t)
      },
      theme,
    )
    const page = await bc.newPage()
    for (const kind of KINDS) {
      const file = `${kind.name}-${theme}.png`
      const entry = { name: kind.name, theme, file }
      manifest.shots.push(entry)
      const needs = kind.needs ?? []
      const unmet = needs.filter((n) => !ctx[n])
      if (unmet.length > 0) {
        entry.status = 'skipped'
        entry.reason = `the demo lacks the entity for this shot: ${unmet.join(', ')}`
        const k = kinds[kind.name]
        k.state = 'skipped'
        k.entity = unmet
        k.error = entry.reason
        console.log(`docs-shots: ${file} SKIPPED (${entry.reason})`)
        continue
      }
      try {
        const path = renderPath(kind.path, ctx)
        entry.path = path
        await page.goto(base + path, { waitUntil: 'load', timeout: 30000 })
        if (kind.ready) {
          await page.waitForSelector(kind.ready, { state: 'visible', timeout: 10000 })
        }
        await page.evaluate(() => document.fonts.ready)
        await page.waitForTimeout(1600) // charts + SSE settle (networkidle never fires with SSE)
        for (const tid of kind.clicks ?? []) {
          await page.click(`[data-testid="${tid}"]`, { timeout: 5000 })
          await page.waitForTimeout(700)
        }
        entry.scrollWidth = await page.evaluate(() => document.documentElement.scrollWidth)
        await page.screenshot({ path: join(OUT_DIR, file), fullPage: false })
        entry.status = 'captured'
        console.log(`docs-shots: ${file} (scrollWidth ${entry.scrollWidth})`)
      } catch (err) {
        entry.status = 'error'
        entry.error = String(err).slice(0, 400)
        console.log(`docs-shots: ${file} FAILED: ${entry.error.split('\n')[0]}`)
      }
    }
    await bc.close()
  }
  await browser.close()

  // the kind's state from its two shots; a failed or skipped kind keeps
  // its previous pair's own date (or has none)
  for (const kind of KINDS) {
    const shots = manifest.shots.filter((s) => s.name === kind.name)
    const k = kinds[kind.name]
    const prev = previous?.[kind.name]
    if (shots.length === THEMES.length && shots.every((s) => s.status === 'captured')) {
      k.state = 'captured'
      k.capturedAt = capturedAt
      k.commit = commit
      delete k.error
      delete k.entity
    } else if (k.state !== 'skipped') {
      k.state = 'failed'
      k.error = shots.find((s) => s.error)?.error ?? 'not captured'
      delete k.entity
    }
    if (k.state !== 'captured' && prev && prev.state !== 'placeholder' && prev.capturedAt) {
      k.previous = { capturedAt: prev.capturedAt, commit: prev.commit ?? null }
    } else {
      delete k.previous
    }
  }

  writeFileSync(MANIFEST, JSON.stringify(manifest, null, 2) + '\n')
  const ok = Object.values(kinds).filter((k) => k.state === 'captured').length
  console.log(`docs-shots: ${ok}/${KINDS.length} kinds captured → ${MANIFEST}`)
  return gateKinds(kinds)
}

// ── ensure: the capture registry + freshness meta, no browser ──
function ensure() {
  mkdirSync(REG_DIR, { recursive: true })
  const manifest = readManifest()
  const kinds = kindsOf(manifest)
  const registry = {}
  const older = []
  const missing = []
  let captured = 0
  let real = 0
  for (const kind of KINDS) {
    const light = join(OUT_DIR, `${kind.name}-light.png`)
    const dark = join(OUT_DIR, `${kind.name}-dark.png`)
    const onDisk = existsSync(light) && existsSync(dark)
    const k = kinds?.[kind.name]
    // a kind shows a real pair when its pair exists on disk and it was
    // captured — now (`captured`), earlier (`old`), or earlier and kept
    // through a failed or skipped attempt (`previous`); a failed or
    // skipped kind without a previous pair, or none at all, is the
    // placeholder
    const state = k?.state ?? 'placeholder'
    const kept = state === 'failed' || state === 'skipped' ? Boolean(k?.previous) : state === 'captured' || state === 'old'
    const hasPair = onDisk && kept
    if (hasPair) real++
    registry[kind.name] = hasPair ? 'real' : 'placeholder'
    // a `captured` kind whose pair is NOT on disk (a hand deletion, a merge
    // that dropped a PNG, a rename without the manifest) is missing — never
    // counted captured, never fresh over an absent pair
    if (hasPair && state === 'captured') captured++
    else if (hasPair) older.push({ name: kind.name, when: k?.previous?.capturedAt ?? k?.capturedAt ?? null, state })
    else missing.push(kind.name)
  }
  writeFileSync(join(REG_DIR, 'shots.json'), JSON.stringify(registry, null, 2) + '\n')

  // the freshness meta: the per-kind counts and the web verdict by
  // content address (R6) — equal → fresh, different → stale, no git →
  // unknown; `state` is fresh only when every kind is captured AND the
  // web verdict is fresh (R8: never fresh over an old or missing kind)
  let meta
  if (!manifest || !kinds) {
    meta = { state: 'none' }
  } else {
    const now = webHash()
    const web = now === null ? 'unknown' : !manifest.webHash ? 'unknown' : manifest.webHash === now ? 'fresh' : 'stale'
    const when = (manifest.capturedAt ?? '').slice(0, 10)
    const sha = manifest.commit ?? 'unknown'
    const total = KINDS.length
    const state = captured === total && web === 'fresh' ? 'fresh' : 'stale'
    meta = { state, when, sha, total, captured, older, missing, web }
  }
  writeFileSync(join(REG_DIR, 'shots-meta.json'), JSON.stringify(meta, null, 2) + '\n')
  console.log(
    `docs-shots: registry written → ${REG_DIR} (${real}/${KINDS.length} real captures, rest placeholders)` +
      (meta.state === 'none' ? '' : `; ${meta.captured}/${meta.total} kinds captured ${meta.when}, ${meta.older.length} older, ${meta.missing.length} missing; web ${meta.web} → ${meta.state}`),
  )
}

// ── the pull request's body table and the red lines ──
function prBody() {
  const manifest = readManifest()
  const kinds = kindsOf(manifest)
  if (!kinds) {
    console.log('(no manifest on disk)')
    return
  }
  console.log(`| kind | state | captured | note |`)
  console.log(`| --- | --- | --- | --- |`)
  for (const kind of KINDS) {
    const k = kinds[kind.name] ?? { state: 'placeholder' }
    const when = (k.capturedAt ?? k.previous?.capturedAt ?? '').slice(0, 10) || '—'
    const note = k.error ? String(k.error).split('\n')[0].slice(0, 80).replace(/\|/g, '\\|') : (k.previous ? 'previous pair kept' : '')
    console.log(`| ${kind.name} | ${k.state} | ${when} | ${note} |`)
  }
  console.log()
  console.log(`captured ${(manifest.capturedAt ?? '').slice(0, 10)} from ${(manifest.commit ?? 'unknown').slice(0, 7)}; webHash ${(manifest.webHash ?? 'unknown').slice(0, 16)}`)
}

function redLines() {
  const kinds = kindsOf(readManifest())
  if (!kinds) {
    console.log('the capture wrote no manifest')
    return
  }
  const red = KINDS.filter((k) => kinds[k.name]?.state !== 'captured')
  if (red.length === 0) {
    console.log('every kind captured')
    return
  }
  for (const kind of red) {
    const k = kinds[kind.name]
    console.log(`- ${kind.name}: ${k.state}${k.error ? ` — ${String(k.error).split('\n')[0]}` : ''}`)
  }
}

const args = process.argv.slice(2)
if (args[0] === '--ensure') {
  ensure()
} else if (args[0] === '--gate') {
  if (!args[1]) {
    console.error('usage: docs-screenshots.mjs --gate <manifest.json>')
    process.exit(2)
  }
  const manifest = JSON.parse(readFileSync(args[1], 'utf8'))
  const kinds = kindsOf(manifest)
  const rc = gateKinds(kinds)
  if (rc !== 0) {
    console.error(`gate: RED — kinds not captured: ${KINDS.filter((k) => kinds?.[k.name]?.state !== 'captured').map((k) => k.name).join(', ')}`)
  } else console.log('gate: green — every kind captured')
  process.exit(rc)
} else if (args[0] === '--pr-body') {
  prBody()
} else if (args[0] === '--red-lines') {
  redLines()
} else {
  const base = args[0] || process.env.DOCS_SHOT_BASE || 'http://127.0.0.1:8670'
  const rc = await capture(base)
  ensure()
  process.exit(rc)
}
