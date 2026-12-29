/**
 * THE FRONTEND AUDIT SWEEP (openspec add-frontend-audit, tasks 1-3)
 *
 * The full-matrix evidence sweep: every route × {390, 820, 1440} ×
 * {light, dark} × {admin, non-admin} × the OPEN state of every
 * dropdown/popover/menu/combobox/dialog/sheet trigger — the manifest
 * FAILING on any trigger the source scan finds that is neither
 * captured nor listed skipped-with-reason.
 *
 * Supersedes the fable Block-0/B1A evidence sweep (its pinned demo
 * entity ids died with the .demo re-seed; this sweep resolves every
 * entity from the live API at run start instead). ON DEMAND, never a
 * gate: `just audit-frontend`.
 *
 * ── RUN DIRECTORY LAYOUT (.review/screens/<run>/) ──────────────────
 *   manifest.json      the full run record — schema below
 *   inventory.json     the generated ROUTE + TRIGGER inventory (from source)
 *   FINDINGS.md        the structured findings skeleton (generated from
 *                      the manifest's measurement failures; the sonnet
 *                      review loop edits/grows it — task 3 reads it)
 *   base-<route>-<theme>-<w>.png          route cells (populated state)
 *   styleguide-sg-<section>-<theme>-<w>.png  the styleguide section cells
 *   open-<key>-<theme>-<w>.png            trigger-open cells
 *   hover-<key>-<theme>-<w>.png           hover-preview cells (desktop
 *                                         widths only — NEVER at 390:
 *                                         hover is meaningless on touch)
 *
 *   Filenames are FLAT: trigger keys sanitize '/'→'_' and '@'→'~'
 *   (a key like TorSheet@views/styleguide/… once nested directories
 *   the flat resume scan never saw — run start flattens any nested
 *   PNG from earlier passes and states the real on-disk count).
 *   state-<name>-<theme>-<w>.png          empty/error/not-found/loading
 *                                         fixtures (route-intercept); the
 *                                         toast cell is an ACTION fixture
 *                                         (the defect T1 transition — the
 *                                         Undo toast, shot DURING its
 *                                         lifetime, its POST answered
 *                                         locally so the demo never
 *                                         mutates)
 *   role-<route>-<role>-<theme>-<w>.png   admin/non-admin cells
 *   scale-<route>-<theme>-<w>.png         the examples-huge scale cells
 *                                         (runs list: the sweep seeds a
 *                                         30d nightly-series window
 *                                         through the public upload API —
 *                                         idempotent, missing refs only)
 *   focus-<route>-<theme>-390.png         focus-visible at 390 (four real
 *                                         Tab presses — skip link, then
 *                                         INTO the surface; the chain of
 *                                         actual targets rides the cell)
 *
 * ── THE MANIFEST SCHEMA (manifest.json) ─────────────────────────────
 *   {
 *     run: { id, startedAt, finishedAt, base, gitHead, args },
 *     matrix: { viewports, themes, roles, quick },
 *     cells: [{
 *       id, kind (base|styleguide|open|hover|state|role|scale|focus),
 *       route, path, theme, viewport (w), role?,
 *       clicks?, fixture?,                 // fixture: how the state was
 *                                          // reached — 'route-intercept',
 *                                          // 'role-intercept', 'seed'
 *       file,                              // the screenshot (run-relative)
 *       measurements: {
 *         scrollWidth, viewportWidth, scrollGate (pass|fail),
 *         minFontPx, minFontExample { text, selector },
 *         smallInteractive [{ tag, testid?, w, h }],
 *         pointer { coarse, hoverNone },  // the touch-emulation evidence
 *                                          // (coarse true only at 390)
 *         axeColorContrast { violations, nodes [{ target, html }] },
 *         panelWidthRatio?,               // open/hover cells: the panel
 *                                          // that APPEARED on the click
 *                                          // (baseline-diffed) ÷ viewportW
 *         panel?,                         // { w, h } of that panel
 *         panelSettle?,                   // open cells: the OPEN-MOTION
 *                                          // WAIT's proof — the fresh panel
 *                                          // held its height frame over frame
 *                                          // with no running animation on it
 *                                          // or its mask:
 *                                          // { stable, appeared, frames, ms,
 *                                          //   h, w, op, anims, maskAnims,
 *                                          //   body: { clientHeight,
 *                                          //   scrollHeight } | null }
 *         axeSkipped?                     // why axe did NOT run — a
 *                                          // timeout/error is recorded,
 *                                          // NEVER a false-clean result
 *       },
 *       triggersSeen [keys],               // runtime DOM triggers on cell
 *       fixtureDetail?,                   // role cells: every intercepted
 *                                         // feed (identity, prefs GET = the
 *                                         // pinned theme, prefs WRITES local)
 *       themeProof?,                      // role cells: <html data-theme> +
 *                                         // the store's owner/bucket theme —
 *                                         // a dark cell that rendered light
 *                                         // is visible in the record
 *       error?                             // capture failure (never silent)
 *     }],
 *     routes: {
 *       inventory [{ record, path, view, cells [...] }],   // from source
 *       skipped { record: reason },
 *       check (pass|fail), failures []
 *     },
 *     triggers: {
 *       inventory [{ key, component, file, line, testid?, hover?,
 *                    routes [record] }],
 *       captured { key: [cell ids] },
 *       skipped  { key: reason },
 *       runtimeOnly [{ cell, key }],       // DOM triggers the source scan
 *                                          // did not predict (informational)
 *       missing  { key: [records tried] }, // not found in any cell's DOM
 *       check (pass|fail), failures []
 *     }
 *   }
 *
 * The check: the sweep exits NON-ZERO when (a) a source trigger is
 * neither captured nor skipped-with-reason, (b) a route record in
 * routes.ts is neither materialized nor skipped-with-reason, or (c) a
 * cell errored. Measurements themselves never fail the run — they are
 * DATA for the review loop (the fable scroll-gate law).
 *
 * ── THE SOURCE SCANS ────────────────────────────────────────────────
 * Routes: web/src/router/routes.ts is parsed at run start (path → view
 * component). Params are materialized against the LIVE demo entities.
 * Trigger families: <TorPopover, <NSelect, <TorToolbarMore, <TorSheet,
 * <TorDialog in every .vue file under web/src, keyed by data-testid
 * (the trigger slot's button for TorPopover; the element attrs for
 * NSelect; the `testid` prop for TorToolbarMore; the panel attrs for
 * TorSheet and TorDialog), else a synthetic file:line key. Route
 * attribution rides a regex import closure from each route's view
 * file (+ App.vue for every non-bare route).
 *
 * Usage: node scripts/screenshot-sweep.mjs [--base URL] [--run ID]
 *        [--quick] [--filter substr] [--phases base,open,...]
 *        [--plan]  (print the inventory + matrix, no browser)
 *        [--axe-timeout-ms N]  (dev: shrink the axe budget to prove
 *                              the axeSkipped surfacing — never a gate)
 * Playwright + axe resolve from web/node_modules; run from anywhere.
 */
import { chromium } from '../web/node_modules/@playwright/test/index.mjs'
import { mkdirSync, writeFileSync, existsSync, readFileSync } from 'node:fs'
import { join, dirname, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(HERE, '..')
const WEB = join(ROOT, 'web')
const SRC = join(WEB, 'src')

// ── CLI ─────────────────────────────────────────────────────────────
const argv = process.argv.slice(2)
const arg = (name, dflt) => {
  const i = argv.indexOf(`--${name}`)
  return i >= 0 ? argv[i + 1] : dflt
}
const flag = (name) => argv.includes(`--${name}`)
const base = arg('base', 'http://127.0.0.1:8670')
const quick = flag('quick') // dev: light theme, 390+1440, trimmed states
const planOnly = flag('plan')
const axeTimeoutMs = Number(arg('axe-timeout-ms', 20000)) // dev: prove the skip path
const filter = arg('filter', '') // only routes whose name matches
const phasesWanted = (arg('phases', '') || '')
  .split(',')
  .map((s) => s.trim())
  .filter(Boolean)
const runId =
  arg('run', '') ||
  `audit-${new Date().toISOString().replace(/[-:T]/g, '').slice(0, 13)}`
const outDir = join(ROOT, '.review', 'screens', runId)
mkdirSync(outDir, { recursive: true })

/** filenames must be FLAT: trigger keys carry '/' and '@'
 *  (TorSheet@views/styleguide/…) — sanitize both ('/'→'_' '@'→'~') */
const safeStem = (s) => s.replace(/\//g, '_').replace(/@/g, '~')

// the one-time hygiene flatten (the fix lane's finding 6): earlier
// passes wrote nested open-* PNGs the FLAT resume scan never saw —
// rename them to their sanitized flat names, prune the emptied dirs
{
  const pngs = []
  const walk = (d) => {
    for (const e of readdirSync(d, { withFileTypes: true })) {
      const p = join(d, e.name)
      if (e.isDirectory()) walk(p)
      else if (e.name.endsWith('.png')) pngs.push(p)
    }
  }
  try {
    walk(outDir)
  } catch {
    /* fresh dir */
  }
  let flattened = 0
  for (const abs of pngs) {
    const rel = relative(outDir, abs).split('\\').join('/')
    if (!rel.includes('/') && !rel.includes('@')) continue // already flat+clean
    const target = join(outDir, safeStem(rel))
    if (!existsSync(target)) {
      renameSync(abs, target)
      flattened++
    }
  }
  if (flattened) {
    const prune = (d) => {
      for (const e of readdirSync(d, { withFileTypes: true })) {
        if (e.isDirectory()) prune(join(d, e.name))
      }
      if (d !== outDir) {
        try {
          rmdirSync(d) // fails on non-empty — deliberately safe
        } catch {
          /* still holds files */
        }
      }
    }
    prune(outDir)
    console.log(`audit: hygiene — flattened ${flattened} nested PNG(s) to sanitized flat names`)
  }
}

const gitHead = (() => {
  try {
    return readFileSync(join(ROOT, '.git', 'HEAD'), 'utf8').trim()
  } catch {
    return 'unknown'
  }
})()

// ── the matrix constants (DESIGN.md's three bands) ─────────────────
// 390 is a PHONE: touch:true drives hasTouch+isMobile on the browser
// context, so @media (pointer: coarse) is TRUE there and the 44px
// coarse-pointer measurement runs against the CSS a phone gets
// (820/1440 stay fine-pointer — the fix lane's finding 1)
const VIEWPORTS = quick
  ? [
      { w: 390, h: 844, tag: 'mobile', touch: true },
      { w: 1440, h: 900, tag: 'desktop' },
    ]
  : [
      { w: 390, h: 844, tag: 'mobile', touch: true },
      { w: 820, h: 1180, tag: 'tablet' },
      { w: 1440, h: 900, tag: 'desktop' },
    ]
const THEMES = quick ? ['light'] : ['light', 'dark']
// hover NEVER on touch: hover cells only at the non-touch widths
const HOVER_WIDTHS = [820, 1440]
const SETTLE = quick ? 900 : 1500 // ms after load (charts + SSE settle)

// ════════════════════════════════════════════════════════════════════
// PART 1 — the source scans (routes + triggers)
// ════════════════════════════════════════════════════════════════════

function read(p) {
  try {
    return readFileSync(p, 'utf8')
  } catch {
    return ''
  }
}

/** every .vue under web/src, as repo-relative posix paths */
function vueFiles() {
  const out = []
  const walk = (d) => {
    let ents
    try {
      ents = readdirSync(d)
    } catch {
      return
    }
    for (const e of ents) {
      const p = join(d, e)
      let st
      try {
        st = statSync(p)
      } catch {
        continue
      }
      if (st.isDirectory()) walk(p)
      else if (p.endsWith('.vue')) out.push(relative(ROOT, p).split('\\').join('/'))
    }
  }
  walk(SRC)
  return out
}
import { readdirSync, statSync, renameSync, rmdirSync } from 'node:fs'

/** strip line and block comments, string-aware (kept simple: this is
 *  route DATA — no regex literals). Comment prose mentioning
 *  name: redirect: path: keys must never reach the token walk: the
 *  pre-guard walker read `resolve({name:'dashboards'})` inside the
 *  dashboards-shell COMMENT and silently renamed project-home */
function stripComments(s) {
  let out = ''
  let i = 0
  let quote = null
  while (i < s.length) {
    const c = s[i]
    const d = s[i + 1]
    if (quote) {
      out += c
      if (c === '\\') {
        out += d ?? ''
        i += 2
        continue
      }
      if (c === quote) quote = null
      i++
    } else if (c === '"' || c === "'" || c === '`') {
      quote = c
      out += c
      i++
    } else if (c === '/' && d === '/') {
      while (i < s.length && s[i] !== '\n') i++
    } else if (c === '/' && d === '*') {
      i += 2
      while (i < s.length && !(s[i] === '*' && s[i + 1] === '/')) i++
      i += 2
    } else {
      out += c
      i++
    }
  }
  return out
}

/** routes.ts → [{ record, path, view }] (view = repo-relative or null
 *  for redirect records). Sequential pairing: each component import
 *  belongs to the nearest preceding path literal. Quote-style agnostic
 *  (single/double/template), comments stripped first.
 *
 *  THE SANITY GUARD (the fix lane's finding 4): the nearest-path
 *  pairing drops/misattributes silently when a path key drifts quote
 *  style or a record loses its view — so (a) the parsed record count
 *  must EQUAL the path-key count in the stripped source (any quote
 *  style), and (b) every non-redirect record must have a view or
 *  children. Both FAIL LOUDLY, never ship a shrunk matrix. */
function scanRoutes() {
  const src = stripComments(read(join(SRC, 'router', 'routes.ts')))
  // walk tokens sequentially (records span lines; children nest):
  // each component import pairs with the nearest preceding path literal
  const records = []
  const token =
    /(path:\s*(?<pq>['"`])(?<path>[^'"`\n]*)\k<pq>)|(name:\s*(?<nq>['"`])(?<name>[^'"`\n]+)\k<nq>)|(?<redirect>redirect\s*:)|(import\(\s*(?<iq>['"`])(?<spec>[^'"`\n]+)\k<iq>\s*\))|(children:\s*\[)/g
  let m = token.exec(src)
  let cur = null
  while (m) {
    if (m.groups.path !== undefined) {
      cur = { path: m.groups.path, name: '', view: null, redirect: false, hasChildren: false }
      records.push(cur)
    } else if (m.groups.name !== undefined && cur) {
      cur.name = m.groups.name
    } else if (m.groups.redirect !== undefined && cur) {
      cur.redirect = true
    } else if (m.groups.spec !== undefined && cur) {
      // '@/views/X.vue' → web/src/views/X.vue
      cur.view = m.groups.spec.replace(/^@\//, 'web/src/')
    } else if (m.groups.children !== undefined && cur) {
      cur.hasChildren = true
    }
    m = token.exec(src)
  }
  // GUARD (a): every path key became a record — count is exact
  const rawPathKeys = (src.match(/(?<![\w$])path\s*:\s*['"`]/g) ?? []).length
  if (records.length !== rawPathKeys) {
    throw new Error(
      `scanRoutes GUARD: ${rawPathKeys} path keys in routes.ts but ${records.length} records parsed — the token walk dropped or mispaired a record (quote-style drift? template path?); fix the walker, never ship a silently shrunk matrix`,
    )
  }
  // GUARD (b): every non-redirect record resolves a view or has children
  const bodiless = records.filter((r) => !r.redirect && !r.view && !r.hasChildren)
  if (bodiless.length) {
    throw new Error(
      `scanRoutes GUARD: records without a view or children (their attribution would be silent garbage): ${bodiless.map((r) => `${r.name || '(unnamed)'} (${r.path})`).join(', ')}`,
    )
  }
  // the unnamed dashboards SHELL parent gets a synthetic name so its
  // closure (DashboardTabs etc.) attributes — the '' child materializes
  // (it is a REAL record: the pre-guard `filter(r => r.path)` dropped it
  // and the comment-polluted project-home compensated by accident)
  for (const r of records) {
    if (!r.name && r.view && /dashboards$/.test(r.path)) r.name = 'dashboards-shell'
  }
  return records
}

/** resolve an import spec against a from-file → repo-relative path */
function resolveSpec(fromFile, spec) {
  let abs
  if (spec.startsWith('@/')) abs = join(WEB, 'src', spec.slice(2))
  else if (spec.startsWith('./') || spec.startsWith('../'))
    abs = resolve(dirname(join(ROOT, fromFile)), spec)
  else return null
  const tries = [
    abs,
    `${abs}.vue`,
    `${abs}.ts`,
    join(abs, 'index.ts'),
  ]
  for (const t of tries) {
    const rel = relative(ROOT, t).split('\\').join('/')
    if (existsSync(join(ROOT, rel))) return rel
  }
  return null
}

/** the regex import closure of a set of entry files (vue/ts, app code) */
function importClosure(entries) {
  const seen = new Set()
  const queue = [...entries.filter(Boolean)]
  while (queue.length) {
    const f = queue.pop()
    if (!f || seen.has(f)) continue
    seen.add(f)
    const src = read(join(ROOT, f))
    if (!src) continue
    const re = /(?:from\s+|import\()\s*['"]([^'"]+)['"]/g
    let m = re.exec(src)
    while (m) {
      const r = resolveSpec(f, m[1])
      if (r && (r.endsWith('.vue') || r.endsWith('.ts')) && r.startsWith('web/src/')) queue.push(r)
      m = re.exec(src)
    }
  }
  return seen
}

/** the trigger scan: the five families in a vue file's template.
 *  Returns [{ component, line, testid?, hover? }] — keyed by
 *  data-testid when present, else a synthetic key at call time. */
function scanTriggersInFile(file) {
  const src = read(join(ROOT, file))
  const out = []
  const lines = src.split('\n')
  const push = (component, line, testid, hover) =>
    out.push({ component, line, testid: testid || null, hover: !!hover })

  /* a trigger's key: the literal attr (data-testid="x"), or a BOUND
   * key whose value is itself static — a single-quoted expression
   * literal (:data-testid="'x'") or a template literal carrying a
   * static prefix (:data-testid="`x-${id}`" — keyMatches reconciles
   * those against runtime keys). Bare identifiers
   * (:data-testid="testid" — the shared components' prop
   * pass-through) stay UNKEYED: their real key lives at the host and
   * rides the host's own scan or a skip-with-reason (S-C6's ruling).
   * fix-audit-cluster-1: the acceptance of bound keys replaced the
   * debt false-positives (runs-props-more-*, label-value-*, … all
   * carried runtime keys all along). */
  const keyFromAttr = (s) => {
    const lit = /(?<![:\w])data-testid="([^"]+)"/.exec(s)
    if (lit) return lit[1]
    const bound = /:data-testid="(?:'([^']+)'|`([^`]+)`)"/.exec(s)
    if (bound) return bound[1] ?? bound[2] ?? null
    return null
  }

  for (let i = 0; i < lines.length; i++) {
    const L = lines[i]
    // <NSelect ... data-testid="x" — attrs may span lines; scan to the
    // tag's closing bracket (max 24 lines, naive but the codebase
    // keeps attr values '>' free)
    for (const comp of ['NSelect', 'TorSheet', 'TorDialog']) {
      const open = `<${comp}`
      const at = L.indexOf(open)
      if (at === -1) continue
      let testid = null
      let attrSrc = ''
      for (let j = i; j < Math.min(i + 24, lines.length); j++) {
        attrSrc += `${lines[j]}\n`
        if (/\/?>\s*$/.test(lines[j]) && j > i) break
        if (j === i && L.slice(at).includes('>')) break
      }
      const tm = keyFromAttr(attrSrc)
      if (tm) testid = tm
      push(comp, i + 1, testid, false)
    }
    // <TorPopover ... trigger="hover-click"?> — the testid rides the
    // TRIGGER SLOT's button; scan forward to #trigger then take the
    // first data-testid within the slot (~30 lines)
    {
      const at = L.indexOf('<TorPopover')
      if (at !== -1) {
        let hover = false
        let slotSrc = ''
        let inSlot = false
        for (let j = i; j < Math.min(i + 60, lines.length); j++) {
          const lj = lines[j]
          if (/trigger="(hover-click|hover)"/.test(lj)) hover = true
          if (!inSlot && /(#trigger|v-slot:trigger)/.test(lj)) inSlot = true
          else if (inSlot) {
            slotSrc += `${lj}\n`
            if (/<\/template>/.test(lj)) break
          }
        }
        const tm = keyFromAttr(slotSrc)
        push('TorPopover', i + 1, tm ?? null, hover)
      }
    }
    // <TorToolbarMore ... testid="x" (a prop). The (?!\w) guard
    // (S-C6): `computed<TorToolbarMoreItem[]>` matched the bare
    // prefix and filed TYPE ANNOTATIONS as unkeyed triggers
    {
      const at = L.search(/<TorToolbarMore(?!\w)/)
      if (at !== -1) {
        let attrSrc = ''
        for (let j = i; j < Math.min(i + 12, lines.length); j++) {
          attrSrc += `${lines[j]}\n`
          if (/>/.test(lines[j]) && j > i) break
          if (j === i && L.slice(at).includes('>')) break
        }
        const tm = /(?<![:\w])(:?testid)="([^"]+)"/.exec(attrSrc)
        push('TorToolbarMore', i + 1, tm ? tm[2] : null, false)
      }
    }
  }
  return out
}

// ════════════════════════════════════════════════════════════════════
// PART 2 — live entity resolution (the demo + examples-huge)
// ════════════════════════════════════════════════════════════════════

async function api(path) {
  const res = await fetch(`${base}/api/v1${path}`)
  if (!res.ok) throw new Error(`${path} → ${res.status}`)
  return res.json()
}

async function resolveEntities() {
  const ent = {}
  const projectsRes = await api('/projects')
  const projects = projectsRes.data ?? []
  ent.project = projects.find((p) => p.id === 'demo')?.id ?? projects[0]?.id
  if (!ent.project) throw new Error('no demo project on the server — run `just demo serve`')
  ent.space = projects.find((p) => p.id === ent.project)?.spaceId || 'general'
  const runsRes = await api(`/projects/${ent.project}/testruns?limit=100`)
  const runs = runsRes.data ?? []
  const finished = runs.filter((r) => r.counters?.total > 0)
  ent.run = finished[0]?.id ?? runs[0]?.id
  ent.runPrev =
    finished.find((r) => r.id !== ent.run && (r.counters?.failed ?? 0) > 0)?.id ??
    finished[1]?.id
  ent.emptyRun = runs.find((r) => (r.counters?.total ?? 0) === 0 && r.lifecycle === 'finished')?.id ?? null
  // a failed result + its case (the report selection + case detail)
  try {
    const resRes = await api(`/projects/${ent.project}/testruns/${ent.run}/results?limit=200`)
    const res = resRes.data ?? []
    const failed = res.find((r) => r.status === 'failed' || r.status === 'broken')
    ent.result = failed?.id ?? res[0]?.id ?? null
    ent.case = failed?.caseId ?? res[0]?.caseId ?? null
  } catch {
    ent.result = null
    ent.case = null
  }
  try {
    const casesRes = await api(`/projects/${ent.project}/testcases?limit=10`)
    ent.case = casesRes.data?.[0]?.id ?? ent.case
  } catch {
    /* caseless demo — case cells skip */
  }
  try {
    const defectsRes = await api(`/projects/${ent.project}/defects?limit=10`)
    ent.defect = defectsRes.data?.[0]?.id ?? null
  } catch {
    ent.defect = null
  }
  try {
    const boardsRes = await api(`/projects/${ent.project}/dashboards`)
    const boards = boardsRes.data ?? []
    const withWidgets = boards.find(
      (b) => Array.isArray(b.doc?.widgets) && b.doc.widgets.length > 0,
    )
    ent.board = withWidgets?.id ?? boards[0]?.id ?? null
    ent.widget = withWidgets?.doc?.widgets?.[0]?.id ?? null
  } catch {
    ent.board = ent.widget = null
  }
  // the examples-huge scale run
  try {
    const hugeRes = await api('/projects/examples-huge/testruns?limit=100')
    const runs = hugeRes.data ?? []
    // the REPORT scale cell wants the 4000-result run — after the
    // nightly-series seed (W2b-8) newer-but-smaller runs sort first,
    // so resolve by result MASS, never recency
    ent.hugeRun =
      runs.reduce(
        (best, r) => ((r.counters?.total ?? 0) > (best?.counters?.total ?? -1) ? r : best),
        null,
      )?.id ?? null
    ent.hugeProject = 'examples-huge'
  } catch {
    ent.hugeRun = null
  }
  // an attachment hash for the bare-attachment route
  ent.attachment = null
  try {
    const r = await fetch(`${base}/api/v1/projects/${ent.project}/testruns/${ent.run}/results/${ent.result}`)
    if (r.ok) {
      const body = await r.json()
      const d = body.data
      ent.attachment = d?.attachments?.[0]?.hash ?? d?.attachments?.[0]?.id ?? null
    }
  } catch {
    /* the route skips honestly */
  }
  return ent
}

// ════════════════════════════════════════════════════════════════════
// PART 2.5 — the runs-scale seed (W2b-8)
// ════════════════════════════════════════════════════════════════════
// The scale cell for the RUNS list held ONE run: the examples-huge
// fixture uploads a single 4000-result testrun, so the runs list's
// virtualization never ran (cases/defects showed 4k rows; the runs
// cell did not). This seeds the missing half through the PUBLIC
// upload API (the same wire the CLI watcher uses — one JSON batch per
// run, auto-resolved by ref, auto-finished): a 30-day window of
// nightly-shaped runs over a stable ~160-test universe with a
// recurring core failing set (the nightly regression shape — the same
// defects every night, a few flaky, the rest green). IDEMPOTENT: only
// refs missing from the project are seeded; existing rows are never
// touched, so re-runs and resumed sweeps are no-ops.
const NIGHTLY_RUNS = 30
const NIGHTLY_TESTS = 160
const nightlyRef = (k) => `scale-nightly#${k}`

/** the stable nightly universe — deterministic per test index i,
 *  NEVER per run k (a series: same tests recurring every night) */
const N_VERBS = ['can pay for', 'can cancel', 'can retry', 'can export', 'can filter', 'can reassign', 'can archive', 'can merge']
const N_NOUNS = ['an order', 'a subscription', 'the invoice', 'a refund', 'the shipment', 'a coupon', 'the receipt', 'a saved search']
const N_ACTORS = ['as guest', 'as registered user', 'as admin', 'as support agent']
const N_SUITES = ['Checkout', 'Authentication', 'Search', 'Payments', 'Profile', 'Inventory', 'Notifications', 'Billing', 'Shipping', 'Access control']
const N_PARENTS = ['Commerce', 'Identity', 'Content', 'Platform', 'Growth', 'Foundations']
const N_OWNERS = ['anna', 'bobrik', 'chen', 'dana']
const N_HOSTS = ['ci-node-01', 'ci-node-02', 'ci-node-03', 'ci-node-04']
// stable failure copy per core test — the same message every night is
// what makes the server's defect clustering read "recurring"
const N_FAIL_MSGS = [
  'expected receipt status "paid", got "pending"',
  'element "submit-button" not visible after 5000ms',
  'expected 3 rows, got 2',
  'golden mismatch: 144 pixels differ (threshold 12)',
]

function nightlyStatus(i, k) {
  if (i % 13 === 0) return 'failed' // the recurring core (≈12 tests)
  if (i % 53 === 0 && k % 2 === 0) return 'broken' // an infra-ish wobble
  if (i % 37 === 0) return 'skipped' // a stable structural skip set
  if (i % 29 === 0 && k % 3 === 1) return 'failed' // the flaky population
  return 'passed'
}

function nightlyCase(i) {
  const suiteIdx = i % N_SUITES.length
  const verb = N_VERBS[i % N_VERBS.length]
  const noun = N_NOUNS[(i >> 3) % N_NOUNS.length]
  const actor = N_ACTORS[(i >> 6) % N_ACTORS.length]
  const name = `${verb} ${noun} ${actor}`
  return {
    name,
    fullName: `nightly.regression.${N_SUITES[suiteIdx].toLowerCase().replace(/[^a-z]+/g, '')}.${name.replace(/[^a-zA-Z0-9]+/g, '_')}`,
    labels: [
      { name: 'parentSuite', value: N_PARENTS[suiteIdx % N_PARENTS.length] },
      { name: 'suite', value: N_SUITES[suiteIdx] },
      { name: 'subSuite', value: 'nightly pack' },
      { name: 'package', value: `com.demo.nightly.${N_SUITES[suiteIdx].toLowerCase().replace(/[^a-z]+/g, '')}` },
      { name: 'story', value: name },
      { name: 'severity', value: i % 13 === 0 ? 'critical' : 'normal' },
      { name: 'owner', value: N_OWNERS[i % N_OWNERS.length] },
      { name: 'host', value: N_HOSTS[i % N_HOSTS.length] },
      { name: 'thread', value: `worker-${(i % 8) + 1}` },
      { name: 'tag', value: 'nightly' },
    ],
  }
}

/** one nightly run's results — run k of 30, started ~03:00, k days back */
function nightlyResults(k) {
  const t0 = Date.now() - (NIGHTLY_RUNS - k + 1) * 86400_000 + 3 * 3600_000
  const out = []
  for (let i = 0; i < NIGHTLY_TESTS; i++) {
    const status = nightlyStatus(i, k)
    const c = nightlyCase(i)
    const start = t0 + i * 977
    const dur = 140 + ((i * 8677 + k * 131) % 36000)
    out.push({
      uuid: `sn${k}-${i}-${((i * 2654435761 + k * 40503) >>> 7).toString(16)}`,
      historyId: `snh-${(i * 7919 + 17).toString(16)}`,
      testCaseId: `snc-${(i * 104729 + 3).toString(16)}`,
      name: c.name,
      fullName: c.fullName,
      status,
      stage: 'finished',
      statusDetails:
        status === 'failed' || status === 'broken'
          ? {
              message: N_FAIL_MSGS[i % N_FAIL_MSGS.length],
              trace: `org.junit.AssertionError: ${N_FAIL_MSGS[i % N_FAIL_MSGS.length]}\n\tat com.demo.nightly.${c.name.replace(/[^a-zA-Z0-9]+/g, '')}Test(NightlyRegression.java:${40 + i})`,
            }
          : {},
      start,
      stop: start + dur,
      labels: c.labels,
    })
  }
  return out
}

async function ensureRunsScale(ent) {
  if (!ent.hugeProject) return // no scale project at all — the recipe seeds it
  let existing = []
  try {
    // THE IDEMPOTENCE SET PAGES (the review's fix 2): a single 100-run
    // window silently re-uploads nightly refs past the first page once
    // the project grows — page until the refs are all seen or the list ends
    existing = []
    for (let cursor = ''; ; ) {
      const pageData = (await api(`/projects/${ent.hugeProject}/testruns?limit=100${cursor}`)).data ?? []
      existing.push(...pageData)
      if (pageData.length < 100) break
      cursor = `&after=${encodeURIComponent(pageData[pageData.length - 1].id)}`
    }
  } catch {
    return // unreadable — the scale cells' own error path speaks below
  }
  const have = new Set(existing.map((r) => r.externalRef))
  const missing = []
  for (let k = 1; k <= NIGHTLY_RUNS; k++) if (!have.has(nightlyRef(k))) missing.push(k)
  if (!missing.length) return
  console.log(
    `audit: seeding the runs-scale fixture — ${missing.length} nightly run(s) onto ${ent.hugeProject} (the ${NIGHTLY_RUNS}d window, ${NIGHTLY_TESTS} tests each)`,
  )
  for (const k of missing) {
    const title = `Nightly regression ${k}/${NIGHTLY_RUNS}`
    const res = await fetch(
      `${base}/api/v1/projects/${ent.hugeProject}/uploads?title=${encodeURIComponent(title)}`,
      {
        method: 'POST',
        headers: { 'content-type': 'application/json', 'x-testrun-ref': nightlyRef(k) },
        body: JSON.stringify(nightlyResults(k)),
      },
    )
    if (!res.ok) {
      // a silent seed failure is exactly the W2b-8 shape again — fail
      // the run LOUDLY instead of shipping a one-run scale cell
      throw new Error(`runs-scale seed: nightly #${k} → ${res.status} ${await res.text().catch(() => '')}`.slice(0, 200))
    }
  }
  console.log(`audit: runs-scale fixture seeded (${NIGHTLY_RUNS} nightly refs now on ${ent.hugeProject})`)
}

// ════════════════════════════════════════════════════════════════════
// PART 3 — the route matrix (materialization + explicit surfaces)
// ════════════════════════════════════════════════════════════════════

// the sections of each scope (openspec simplify-settings-sections, R1):
// Global's, and the Project's beside its General cells below
const SETTINGS_TOPICS = [
  'spaces',
  'virtual-projects',
  'labels',
  'defects',
  'requirements',
  'milestones',
  'links',
  'variables',
  'server',
]
const SETTINGS_PROJECT_TOPICS = [
  'reports',
  'filters',
  'labels',
  'defects',
  'detection-policy',
  'detectors',
  'requirements',
  'milestones',
]
const PREFS_SECTIONS = ['appearance', 'defaults', 'notifications', 'connection']
const PREFS_ACCOUNT = ['profile', 'tokens', 'sessions'] // signed-in only
const STYLEGUIDE_SECTIONS = [
  'Motion', 'TorCollapsible', 'TorCopyButton', 'TorCounterBar', 'TorDialog',
  'TorEmptyState', 'TorEntityId', 'TorEntityIdCard', 'TorErrorState',
  'TorFullscreen', 'TorIcon', 'TorLiveDot', 'TorLoadMore', 'TorMetaLine',
  'TorNewItemsPill', 'TorPopover', 'TorResourceState', 'TorSheet',
  'TorSkeleton', 'TorSplitDivider', 'TorStatusChip', 'TorStatusCounts',
  'TorStatusCount', 'TorStatusLabel', 'TorStatusLetter', 'TorToolbarMore',
  'TorZenPill',
]

/** route records that need no cell of their own — WITH REASONS (the
 *  honest ledger; the route check reads it) */
const ROUTE_SKIPS = {
  'dashboards-shell': "the unnamed dashboards SHELL parent record — its '' child record materializes the surface; the shell's own surfaces (DashboardTabs) attribute onto it",
  'testrun-detail': 'a redirect record onto testrun-report — captured there (routes.ts retires the bare run URL)',
  'report-legacy': 'a redirect record onto the space-scoped report — SPA boot redirect only',
  'report-legacy-testorama': 'a redirect record onto the space-scoped report — same engine as report-legacy',
  'defect-compare': 'a redirect record onto compare-mode (defect) — captured there',
  'project-space-redirect': 'a resolver record: flat /projects/{p}/… → space-scoped — every project cell exercises it (goto follows the server 301; the SPA re-expands)',
}

/** materialize a routes.ts record into capture paths. Returns
 *  [{ name, path, clicks?, hash? }] */
function materialize(rec, ent) {
  const P = (p) => `/spaces/${ent.space}/projects/${ent.project}${p}`
  const byName = {
    styleguide: [{ name: 'styleguide', path: '/_styleguide' }],
    landing: [{ name: 'landing', path: '/' }],
    dashboard: [{ name: 'projects', path: '/projects' }],
    space: [
      { name: 'space', path: `/spaces/${ent.space}` },
      { name: 'space-id-unknown', path: '/spaces/zz-no-such-space' },
    ],
    'project-home': [{ name: 'project-home', path: P('') }],
    dashboards: [{ name: 'dashboards', path: P('/dashboards') }],
    'dashboards-manage': [{ name: 'dashboards-manage', path: P('/dashboards/manage') }],
    board: ent.board ? [{ name: 'board', path: P(`/dashboards/${ent.board}`) }] : [],
    'board-edit': ent.board ? [{ name: 'board-edit', path: P(`/dashboards/${ent.board}/edit`) }] : [],
    'board-widget': ent.board && ent.widget
      ? [{ name: 'board-widget', path: P(`/dashboards/${ent.board}/widgets/${ent.widget}`) }]
      : [],
    cases: [{ name: 'cases', path: P('/testcases') }],
    'case-detail': ent.case
      ? [
          { name: 'case-detail', path: P(`/testcases/${ent.case}`) },
          // the description card stands behind the runs, on its own tab
          { name: 'case-detail-metadata', path: P(`/testcases/${ent.case}?tab=metadata`) },
        ]
      : [],
    'case-metrics': ent.case ? [{ name: 'case-metrics', path: P(`/testcases/${ent.case}/metrics`) }] : [],
    testruns: [{ name: 'testruns', path: P('/testruns') }],
    milestones: [{ name: 'milestones', path: P('/milestones') }],
    'testrun-report': [
      { name: 'report', path: P(`/testruns/${ent.run}/report`) },
      ...(ent.result
        ? [
            { name: 'report-detail', path: P(`/testruns/${ent.run}/report/#${ent.result}`) },
            // what describes the test: the detail's second tab
            { name: 'report-detail-metadata', path: P(`/testruns/${ent.run}/report/?tab=metadata#${ent.result}`) },
          ]
        : []),
      ...(ent.emptyRun
        ? [{ name: 'report-empty', path: P(`/testruns/${ent.emptyRun}/report`) }]
        : []),
      // add-project-git-link task 8.1: the Meta pane's Links section —
      // the repository-built links render there; the hash grammar's tab
      // segment picks the pane (no click needed)
      { name: 'report-meta', path: P(`/testruns/${ent.run}/report/#tab=meta`) },
      // the bare chrome-off report (?nav=0 — the derived bare surface)
      { name: 'report-bare', path: P(`/testruns/${ent.run}/report?nav=0`) },
    ],
    'testrun-compare': ent.run && ent.runPrev
      ? [{ name: 'compare', path: P(`/testruns/${ent.run}/compare?base=${ent.runPrev}`) }]
      : [],
    'report-external': ent.result
      ? [{ name: 'report-external', path: P(`/testruns/${ent.run}/report/external/${ent.result}`) }]
      : [],
    'report-compare': [{ name: 'report-compare', path: `/testruns/${ent.run}/report/compare-awesome-testorama` }],
    'compare-results': [{ name: 'compare-entry', path: P('/compare') }],
    defects: [{ name: 'defects', path: P('/defects') }],
    'defect-detail': ent.defect ? [{ name: 'defect-detail', path: P(`/defects/${ent.defect}`) }] : [],
    settings: [
      { name: 'settings-global-general', path: `/settings?scope=global&section=general` },
      ...SETTINGS_TOPICS.map((t) => ({ name: `settings-global-${t}`, path: `/settings?scope=global&section=${t}` })),
      { name: 'settings-project-general', path: `/settings?scope=project&project=${ent.project}&section=general` },
      ...SETTINGS_PROJECT_TOPICS.map((t) => ({ name: `settings-project-${t}`, path: `/settings?scope=project&project=${ent.project}&section=${t}` })),
      // add-project-git-link task 8.1: the repository form (the seeds set
      // no repository: the fresh pair). The old Links address, which opens
      // General now: two landed recipes read the cell
      { name: 'settings-project-links', path: `/settings?scope=project&project=${ent.project}&section=links` },
    ],
    preferences: [
      { name: 'preferences', path: '/preferences' },
      ...PREFS_SECTIONS.map((s) => ({ name: `preferences-${s}`, path: `/preferences/${s}` })),
    ],
    storage: [{ name: 'storage', path: '/storage' }],
    login: [{ name: 'login', path: '/login' }],
    'bare-attachment': ent.attachment
      ? [{ name: 'bare-attachment', path: `/testruns/${ent.run}/attachments/${ent.attachment}` }]
      : [],
    'not-found': [{ name: 'not-found', path: '/zz-not-a-route' }],
  }
  // compare-mode: three cells (the mode changes the entity)
  if (rec.name === 'compare-mode') {
    return [
      ent.result ? { name: 'compare-history', path: P(`/compare/history?run=${ent.run}&result=${ent.result}`) } : null,
      ent.result ? { name: 'compare-matrix', path: P(`/compare/matrix?run=${ent.run}&result=${ent.result}`) } : null,
      ent.defect ? { name: 'compare-defect', path: P(`/compare/defect?defect=${ent.defect}`) } : null,
    ].filter(Boolean)
  }
  return byName[rec.name] ?? []
}

// the skips for entity-missing records (computed at runtime — the
// check needs REASONS, never silent absences)
function entitySkipReason(rec) {
  const needs = {
    board: 'no dashboard on the demo (GET /dashboards empty)',
    'board-edit': 'no dashboard on the demo (GET /dashboards empty)',
    'board-widget': 'no widget-bearing board on the demo',
    'case-detail': 'no testcase on the demo',
    'case-metrics': 'no testcase on the demo',
    'testrun-compare': 'no comparable run pair on the demo',
    'report-external': 'no result on the demo run',
    'compare-mode': 'no result/defect on the demo for any compare mode',
    'bare-attachment': 'no attachment found on the demo run (GET result detail)',
  }
  return needs[rec.name] ?? null
}

// ════════════════════════════════════════════════════════════════════
// PART 4 — the trigger inventory: scan + route attribution + skips
// ════════════════════════════════════════════════════════════════════

/** curated skips — every entry names WHY the demo cannot capture it.
 *  Categories the brief names: toasts (captured as state cells where
 *  reachable), tooltips (hover-only → captured at desktop widths,
 *  never at 390), mobile nav + bottom bar (they ARE the 390 base
 *  captures), empty/error/not-found/loading (state cells), scale
 *  cells, long-text fixtures, focus-visible at 390. */
const TRIGGER_SKIPS = {
  // — hover-only surfaces with no click-pin key —
  'NavInfoItem@nav/NavInfoItem.vue': 'tooltip: a hover-preview info affordance — hover cells cover the tooltip class at desktop widths; never at 390 (hover is meaningless on touch)',
  'TorPopover@components/ui/TorEntityId.vue:227': 'the entity-id hover preview: keyed per-instance by the host (the runtime keys entity-id-*); the TorPopover section cell captures the engine open',
  'TorPopover@components/filter/TorGroupByPicker.vue:293': "the picker's trigger is keyed by its testid prop at the host (defaults 'group-by'; tree/sidebar pass their own) — captured as the host keys (group-by, tree-group-by cells)",
  'TorPopover@components/ui/TorToolbarMore.vue:53': "the more-menu popover's trigger IS the host's testid prop (cases-toolbar-more, testruns-toolbar-more, …) — captured at those keys; the internal site cannot carry a static one without shadowing the host's",
  // — contexts the demo dataset cannot reach —
  'MergeDefects@defects/MergeDefects.vue': 'requires two selected defects in the triage queue (bulk selection flow) — not reachable in a passive sweep; covered when the defects zone lane specs its journey',
  'merge-target': 'requires two selected defects in the triage queue (bulk selection flow) — not reachable in a passive sweep; covered when the defects zone lane specs its journey',
  'IssueComposer@defects/IssueComposer.vue': 'requires a configured external issue tracker (the composer opens from a defect with a tracker link) — the demo has no tracker integration',
  'issue-composer': 'requires a configured external issue tracker (the composer opens from a defect with a tracker link) — the demo has no tracker integration',
  'space-switcher': 'v-if spaceOptions.length > 1 (App.vue) — the demo carries ONE implicit space (general); the multi-space rendering rides the spaces journeys',
  'space-switcher-mini': 'the rail-mini variant of the space switcher — same 2+ spaces gate as space-switcher',
  'pref-start-project': 'renders only when the default start page IS a project (pref-start-page captured; the project picker mounts conditionally under it)',
  'report-tags-btn': 'the tags menu is driven by the run\u2019s tagOptions — the demo run carries no tags (the popover opens empty-less); pending a tagged fixture',
  'compare-base-run': 'the DefectComparePicker mounts with compare-able occurrences — the demo defect lacks the pairing context; rides the compare journeys',
  'compare-current-run': 'the DefectComparePicker mounts with compare-able occurrences — the demo defect lacks the pairing context; rides the compare journeys',
  'links-type-select': 'the Links tab type filter renders with link rows present — the demo defect carries none',
  'ms-delete-ask': 'needs an existing milestone-source row (ms-delete-<id>) — the demo sources card starts empty; the ms-add chain covers the form',
  'metric-picker': 'the metric panel\u2019s controls render with metric series present — the demo case carries no metric history (the panel shows its empty state); rides the metric-history journeys',
  'metric-window': 'the metric panel\u2019s controls render with metric series present — see metric-picker',
  'metric-groupby': 'the metric panel\u2019s controls render with metric series present — see metric-picker',
  'metric-dims': 'the metric panel\u2019s controls render with metric series present — see metric-picker',
  'quick-chips-more': 'the quick-favorite chips overflow menu renders when saved filters overflow the bar — the demo user carries none',
  'milestone-merge-target': 'the merge picker mounts inside the milestone row\u2019s merge flow (a two-milestone selection) — not reachable in a passive sweep; the milestones journeys own it',
  'bottombar-space-switcher': 'the bottom bar\u2019s space switcher — same 2+ spaces gate as space-switcher (the demo carries one implicit space)',
  'sg-dialog-stack-pop': 'a popover nested INSIDE the styleguide stacking demo\u2019s first dialog — two levels deep; stack-1 capture shows the nesting engine',
  'cmp-groupby': 'the compare-mode group-by select renders in the matrix grouping bar — conditional on the mode\u2019s grouping context; rides the compare journeys',
  'pt-editor-type': 'the property-type editor opens from a registry row\u2019s edit button (pt-edit-*) — the demo\u2019s registry carries no rows; rides the settings journeys',
  'import-preview': 'the import preview rides a file-picker flow (choose export → preview) — not reachable in a passive sweep; the settings journeys own it',
  'pat-reveal': 'the token reveal only appears inside a COMPLETED mint flow (pat-mint-dialog captured; the reveal is its second step)',
  'sg-dialog-stack-2': 'the second level of the styleguide stacking demo — opens from inside stack-1 (nested layer demo); stack-1 capture shows the nesting engine',
  'config-groupby': 'the widget config panel mounts only for a SELECTED widget in the builder (select → panel) — a canvas interaction the board-edit journeys own',
  'config-source': 'the widget config panel mounts only for a SELECTED widget in the builder — see config-groupby',
  'config-kpi': 'the widget config panel mounts only for a SELECTED widget in the builder — see config-groupby',
  'config-xlabels': 'the widget config panel mounts only for a SELECTED widget in the builder — see config-groupby',
  'config-runlabel': 'the widget config panel mounts only for a SELECTED widget in the builder — see config-groupby',
  'config-legend': 'the widget config panel mounts only for a SELECTED widget in the builder — see config-groupby',
}

/** click chains that OPEN a keyed panel (the key is the PANEL's
 *  testid — TorDialog/TorSheet panels — or a trigger needing a
 *  warm-up chain); values are data-testid click chains, with
 *  { prefix } for the first [data-testid^=prefix] match and
 *  { fill, value } to type a value and press Enter (a trigger that
 *  stands only once the page holds something; the cell is reloaded
 *  after it) */
const OPEN_CLICKS = {
  'filter-dialog': [{ fill: 'filter-input', value: 'verdict==failed' }, 'filter-expand'], // Expand stands with an applied filter only
  'filter-help-dialog': ['filter-add', 'filter-picker-help'], // S-C6: the PANEL is filter-help-dialog; the OPENER is the picker's foot verb
  'result-defect-links-attach': ['detail-tab-defects', 'result-defect-links-attach'], // S-C6: the warm-up tab click makes the attach button render (it measured ZERO-SIZE inside the inactive pane — the old skip died; probe-verified chain)
  'project-create-dialog': ['project-new'],
  'pat-mint-dialog': ['pat-mint-open'],
  'ms-delete-ask': [{ prefix: 'ms-delete-' }],
  'dashboard-more-sheet': ['dashboard-more-trigger'], // compact only — WIDTH_GATE
  'bottombar-more-sheet': ['bottombar-more'], // 390 only — WIDTH_GATE
  'hide-confirm-dialog': ['report-menu', 'menu-hide'],
  'sg-dialog-form': ['sg-dialog-form-open'],
  'sg-dialog-dirty': ['sg-dialog-dirty-open'],
  'sg-dialog-stack-1': ['sg-dialog-stack-open'],
  'sg-dialog-popover-open': ['sg-dialog-form-open', 'sg-dialog-popover-open'],
  'sg-sheet-popover-open': ['sg-sheet-open', 'sg-sheet-popover-open'],
  'TorSheet@views/styleguide/sections/TorSheet.vue:75': ['sg-sheet-open'],
  'TorSheet@views/styleguide/sections/TorSheet.vue:121': ['sg-sheet-bottom-open'],
  // nested: the panel mounts inside another panel that opens first
  'new-dashboard-start': ['new-dashboard'],
  'settings-time': ['builder-settings'],
  'settings-refresh': ['builder-settings'],
  'ms-kind': ['ms-add'],
  'milestone-create-kind': ['milestone-create-toggle'],
  'vp-form-space': ['vp-new'],
  'vp-form-members': ['vp-new'],
  'pt-editor-type': [{ prefix: 'pt-edit-' }],
  'notif-event': ['notif-create-open'],
  'notif-channel': ['notif-create-open'],
}

/** keyboard-invoked panels (the global key ladder, ui/keys.ts) */
const OPEN_KEYS = {
  'tor-help-dialog': '?',
  'keyboard-help': '?',
}

/** triggers that only exist at compact widths (v-if compact) —
 *  attempted nowhere else, never counted missing */
const WIDTH_GATE = {
  'dashboard-more-sheet': [390],
  'bottombar-more-sheet': [390],
  'bottombar-space-switcher': [390],
}

/** route/url-bound sheets with no testid: their OPEN state IS a base
 *  cell's capture (evidence pointer, verifiable in the screenshot) */
const CAPTURED_BY_URL = {
  'TorSheet@views/TestRunReportView.vue:4592':
    'route-bound detail sheet — the report-detail cells at 390 (the #<result> URL selection opens it; no testid on the panel — keying debt)',
  'TorSheet@views/CasesView.vue:1519':
    'route-bound detail sheet — the case-detail cells at 390 (the URL selection opens it; no testid on the panel — keying debt)',
  'TorSheet@views/DefectsView.vue:1320':
    'route-bound detail sheet — the defect-detail cells at 390 (the URL selection opens it; no testid on the panel — keying debt)',
}

/** does an inventory key (possibly a template literal) match a
 *  runtime key? `runs-props-more-${group.key}` matches
 *  runs-props-more-open etc. */
function keyMatches(invKey, domKey) {
  if (invKey === domKey) return true
  const doll = invKey.indexOf('${')
  if (doll > 0) return domKey.startsWith(invKey.slice(0, doll))
  return false
}

function buildTriggerInventory(routeRecords) {
  const files = vueFiles()
  const byFile = new Map()
  for (const f of files) {
    const t = scanTriggersInFile(f)
    if (t.length) byFile.set(f, t)
  }
  // route attribution: the import closure of each record's view
  const closures = new Map() // file → Set<routeName>
  const addTo = (file, route) => {
    if (!closures.has(file)) closures.set(file, new Set())
    closures.get(file).add(route)
  }
  const shellClosure = importClosure(['web/src/App.vue'])
  for (const rec of routeRecords) {
    if (!rec.view) continue
    // the unnamed dashboards SHELL record materializes no cells of its
    // own (its '' child does) — credit its closure to 'dashboards' so
    // DashboardTabs' sheet gets attempted on the dashboards cells
    const names = rec.name === 'dashboards-shell' ? [rec.name, 'dashboards'] : [rec.name]
    for (const f of importClosure([rec.view])) {
      for (const n of names) addTo(f, n)
    }
  }
  // the styleguide loads its sections through import.meta.glob — the
  // regex walk cannot see it; attribute the section files directly
  for (const f of vueFiles()) {
    if (f.includes('/styleguide/sections/')) addTo(f, 'styleguide')
  }
  const inventory = []
  for (const [file, ts] of byFile) {
    for (const t of ts) {
      const key = t.testid
        ? t.testid
        : `${t.component}@${file.replace(/^web\/src\//, '')}:${t.line}`
      let routes = [...(closures.get(file) ?? [])]
      const inShell = shellClosure.has(file)
      if (inShell) routes.push('__shell__')
      if (routes.length === 0) {
        // not reachable from any route record — e.g. mounted by
        // journeys only. Attributed to nothing; the skip ledger must
        // name it or the check fails.
        routes = []
      }
      inventory.push({ key, component: t.component, file, line: t.line, testid: t.testid, hover: t.hover, routes })
    }
  }
  return inventory
}

// ════════════════════════════════════════════════════════════════════
// PART 5 — the browser sweep
// ════════════════════════════════════════════════════════════════════

// panels measured for the width law. The MASK is deliberately
// EXCLUDED (.n-modal-mask is full-viewport: including it made every
// dialog's ratio a meaningless 1.0 — the fix lane's finding 5).
// TorDialog's [data-tor-layer] wrapper is also full-viewport, but its
// [role=dialog] child IS the box to measure (bar+body+foot: full-bleed
// at 390 by the mobile law, card-sized centered at desktop) — the
// wrapper sorts BEFORE it in DOM order, so last-visible picks the box.
// Children are NOT matched: .n-modal > * would measure a fragment
// (the 41px foot), not the dialog
const PANEL_SEL =
  '[data-tor-layer] > *, .v-binder-follower-container > *, .n-base-select-menu, [role="dialog"], [role="menu"], [role="listbox"]'
// the anything-open check for closePanels — the mask INCLUDED (a mask
// up means a modal is open and must close before the next cell)
const OPEN_ANY_SEL = `${PANEL_SEL}, .n-modal-mask`
// a panel's identity: tag + leading classes + geometry — identical
// formula everywhere so the before/after baseline diff is honest
const PANEL_SIG_EXPR =
  "p.tagName.toLowerCase() + '|' + [...p.classList].join('.') + '|' + Math.round(r.left) + ',' + Math.round(r.top) + ',' + Math.round(r.width) + ',' + Math.round(r.height)"
// the baseline: signatures of every VISIBLE panel before a click
const PANEL_BASELINE_JS = `(() =>
  [...document.querySelectorAll('${PANEL_SEL}')]
    .filter((p) => {
      const r = p.getBoundingClientRect()
      return r.width > 10 && r.height > 10
    })
    .map((p) => {
      const r = p.getBoundingClientRect()
      return ${PANEL_SIG_EXPR}
    })
)()`

const MEASURE_JS = `(() => {
  const doc = document.documentElement
  const out = { scrollWidth: doc.scrollWidth }
  // smallest computed font over VISIBLE text
  let minFont = null, minEx = null
  const els = document.querySelectorAll('body *')
  for (const el of els) {
    if (el.children.length > 0) continue
    const text = (el.textContent || '').trim()
    if (!text) continue
    const cs = getComputedStyle(el)
    if (cs.display === 'none' || cs.visibility === 'hidden' || Number(cs.opacity) === 0) continue
    const r = el.getBoundingClientRect()
    if (r.width < 2 || r.height < 2) continue
    const fs = parseFloat(cs.fontSize)
    if (!Number.isNaN(fs) && (minFont === null || fs < minFont)) {
      minFont = fs
      minEx = { text: text.slice(0, 40), selector: el.tagName.toLowerCase() + (el.dataset?.testid ? '[' + el.dataset.testid + ']' : '') + '.' + (el.className && typeof el.className === 'string' ? el.className.split(' ')[0] : '') }
    }
  }
  out.minFontPx = minFont
  out.minFontExample = minEx
  // interactive boxes (the 44px coarse-pointer floor matters at 390;
  // recorded at every width, flagged per-width by FINDINGS)
  const INT = 'button, a[href], input, select, textarea, summary, [role="combobox"], [role="button"], [role="tab"], [role="switch"], [role="checkbox"], [role="menuitem"], [role="option"]'
  const small = []
  for (const el of document.querySelectorAll(INT)) {
    const cs = getComputedStyle(el)
    if (cs.display === 'none' || cs.visibility === 'hidden' || Number(cs.opacity) === 0) continue
    const r = el.getBoundingClientRect()
    if (r.width < 1 || r.height < 1) continue
    if (r.width < 44 || r.height < 44) {
      small.push({ tag: el.tagName.toLowerCase(), testid: el.dataset?.testid ?? null, w: Math.round(r.width), h: Math.round(r.height) })
    }
    if (small.length >= 80) break
  }
  out.smallInteractive = small
  // open panels (the dropdown width ÷ viewport measurement). Every
  // visible panel carries a signature so the open pass can tell the
  // panel that APPEARED on a click from pre-existing ones
  const panels = [...document.querySelectorAll('${PANEL_SEL}')]
  const visible = panels.filter((p) => {
    const r = p.getBoundingClientRect()
    return r.width > 10 && r.height > 10
  })
  out.panels = visible.map((p) => {
    const r = p.getBoundingClientRect()
    return { sig: ${PANEL_SIG_EXPR}, w: Math.round(r.width), h: Math.round(r.height) }
  })
  if (visible.length) {
    const r = visible[visible.length - 1].getBoundingClientRect()
    out.panel = { w: Math.round(r.width), h: Math.round(r.height) }
  }
  // the pointer class — the touch-emulation evidence (coarse only at 390)
  out.pointer = {
    coarse: matchMedia('(pointer: coarse)').matches,
    hoverNone: matchMedia('(hover: none)').matches,
  }
  // runtime trigger keys (validates the static inventory)
  const seen = []
  for (const el of document.querySelectorAll('[aria-haspopup], [role="combobox"], .n-base-selection')) {
    const cs = getComputedStyle(el)
    if (cs.display === 'none' || cs.visibility === 'hidden') continue
    const r = el.getBoundingClientRect()
    if (r.width < 2) continue
    const k = el.dataset?.testid
      ? el.dataset.testid
      : el.getAttribute('aria-label')
        ? 'aria:' + el.tagName.toLowerCase() + '[' + el.getAttribute('aria-label').slice(0, 30) + ']'
        : 'aria:' + el.tagName.toLowerCase() + '@' + Math.round(r.top)
    seen.push(k)
  }
  out.triggersSeen = seen
  return out
})()`

async function runAxeContrast(page) {
  try {
    const r = await Promise.race([
      page.evaluate(
        `axe.run(document, { runOnly: { type: 'rule', values: ['color-contrast'] } }).then(r => ({
          violations: r.violations.map(v => ({
            id: v.id, impact: v.impact, help: v.help,
            nodes: (v.nodes || []).slice(0, 5).map(n => ({ target: n.target, html: (n.html || '').slice(0, 160) })),
            count: (v.nodes || []).length,
          })),
        }))`,
      ),
      // a timeout is NEVER a clean result: the old resolve shape
      // ({ violations: [] }) read as zero violations — the fix lane's
      // finding 3. Record the skip; FINDINGS + the manifest surface it
      new Promise((resolve) => setTimeout(() => resolve({ axeTimeout: true }), axeTimeoutMs)),
    ])
    if (r && r.axeTimeout) {
      return { axeSkipped: `axe timed out after ${axeTimeoutMs}ms — contrast NOT verified (a timeout is not a clean result)` }
    }
    return r
  } catch (err) {
    return { axeSkipped: `axe errored: ${String(err).slice(0, 120)} — contrast NOT verified` }
  }
}

async function settle(page, ms = SETTLE) {
  await page.waitForTimeout(ms)
}

/** click a trigger by testid. JS clicks (el.click()) — the physical
 *  pointer path races the layer engine's outside-close registration
 *  on some surfaces (verified by probe: filter-expand opens reliably
 *  via JS, never via the physical click); the e2e journeys own the
 *  real pointer paths — the sweep captures OPEN STATES. */
async function clickByTestid(page, sel, waitVisibleMs = 1500) {
  const found = await page.locator(sel).count()
  if (!found) return false
  try {
    await page.waitForSelector(`${sel}:not([disabled])`, { state: 'visible', timeout: waitVisibleMs })
  } catch {
    return false
  }
  await page.evaluate((s) => {
    const el = document.querySelector(s)
    if (el instanceof HTMLElement) el.click()
  }, sel)
  return true
}

// ── THE OPEN-MOTION-STABLE WAIT (the harness fix lane, fix 3) ───────
// The open pass used a fixed waitForTimeout(450) after every trigger
// click — a guess timed for the mask's ~280-300ms fade, paid twice on
// a plain click (900ms) and once more per chain step. Now the panel
// that APPEARED on the click must be SETTLED: a non-zero height that
// holds frame over frame, with no open motion still running on it or
// on its mask.
//
// NEVER transitionend: TorDialog's body has no transition of its own
// (the panel pops through the tor-pop-in keyframe, the mask fades — a
// body listener never fires, and every non-dialog panel would hang the
// pass). Height alone is NOT the open-motion signal either — probed
// live: the panel's rect is at its FULL height from the first sample
// (the pop is opacity-only in effect), while the mask runs a CSS
// `transition: opacity` 0→1 over ~300ms that starts ~30-60ms AFTER the
// trigger. Two equal frames can therefore be read mid-fade (the first
// run of this wait recorded a "stable" mask at opacity 0.50 and one at
// 0). So the settled gate is three things at once, read per frame:
//   1. the panel's height is non-zero and equal to the previous frame's
//      (catches a panel still resizing — lazy content, a menu);
//   2. NO running animation/transition on the panel itself
//      (`getAnimations()`, own only — the tor-pop-in keyframe);
//   3. NO running animation/transition on the top mask (its opacity
//      transition). Own animations only, never the subtree: a pulsing
//      live-dot inside a body must not hold the wait.
// The mask's computed opacity and the animation counts ride the proof.
//
// The floor only spares a few empty polls before the panel is in the
// DOM (a panel not yet there is "not settled", never a false stable).
// The ceiling turns a never-settling panel (a resizing spinner, a panel
// that never appears) into recorded data — `stable: false` in the cell —
// instead of a hang. The proof rides every open cell
// (measurements.panelSettle): frames watched, ms, the panel's box, the
// animation counts, and for dialogs the BODY's clientHeight vs
// scrollHeight — the max-height-cap question (is content hidden below
// the fold?) is answered by the record, never by a pixel guess.
const PANEL_SETTLE_FLOOR_MS = 50
const PANEL_SETTLE_MAX_MS = 2000 // never-settling = data, not a hang

/** one in-page wait: the FRESH panel (not in the pre-click baseline;
 *  falling back to the last visible panel) settled across rAF frames */
const PANEL_SETTLE_JS = (baseline) => `(() => new Promise((resolve) => {
  const baseSet = new Set(${JSON.stringify([...baseline])})
  const t0 = performance.now()
  const sigOf = (p) => { const r = p.getBoundingClientRect(); return ${PANEL_SIG_EXPR} }
  const read = () => {
    const visible = [...document.querySelectorAll('${PANEL_SEL}')].filter((p) => {
      const r = p.getBoundingClientRect()
      return r.width > 10 && r.height > 10
    })
    const fresh = visible.filter((p) => !baseSet.has(sigOf(p)))
    const target = fresh.length ? fresh[fresh.length - 1] : (visible.length ? visible[visible.length - 1] : null)
    if (!target) return { appeared: false, box: null }
    const r = target.getBoundingClientRect()
    const masks = document.querySelectorAll('.n-modal-mask')
    const mask = masks.length ? masks[masks.length - 1] : null
    const body = target.querySelector('.tor-dlg-body, .tor-sheet-body')
    return {
      appeared: fresh.length > 0,
      box: {
        h: r.height, w: r.width,
        op: mask ? Number(getComputedStyle(mask).opacity) : null,
        // OWN animations/transitions only (no subtree)
        anims: target.getAnimations().length,
        maskAnims: mask ? mask.getAnimations().length : 0,
        body: body ? { clientHeight: body.clientHeight, scrollHeight: body.scrollHeight } : null,
      },
    }
  }
  let prev = read()
  let frames = 0
  const tick = () => {
    frames++
    const cur = read()
    const a = prev.box, b = cur.box
    const settled = !!a && !!b && b.h > 0
      && Math.abs(b.h - a.h) < 0.01 && Math.abs(b.w - a.w) < 0.01
      && a.anims === 0 && b.anims === 0 && a.maskAnims === 0 && b.maskAnims === 0
    const ms = Math.round(performance.now() - t0)
    if (settled) return resolve({ stable: true, appeared: cur.appeared, frames, ms, ...b })
    if (performance.now() - t0 > ${PANEL_SETTLE_MAX_MS}) return resolve({ stable: false, appeared: cur.appeared, frames, ms, ...(b ?? { h: null, w: null, op: null, anims: null, maskAnims: null, body: null }) })
    prev = cur
    requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
}))()`

/** the floor, then the in-page rAF-rAF wait. Returns the proof object
  *  (never throws — a page that died mid-wait records stable:false) */
async function waitPanelSettled(page, baseline = []) {
  await page.waitForTimeout(PANEL_SETTLE_FLOOR_MS)
  try {
    return await page.evaluate(PANEL_SETTLE_JS(baseline))
  } catch (err) {
    return { stable: false, appeared: false, error: String(err).slice(0, 120) }
  }
}

/** Open a trigger and WAIT FOR ITS PANEL (never a timer): returns the
 *  settle proof (truthy) once the panel that appeared holds its height
 *  across rAF-rAF, or null when the trigger could not be clicked. The
 *  pre-click baseline tells the wait which panel is FRESH; a chain
 *  step re-baselines so the next step waits on ITS panel, not the
 *  surface it opened. */
async function clickTrigger(page, key, testid, component, baseline = []) {
  // keyboard-invoked panels first (the global key ladder)
  if (OPEN_KEYS[key]) {
    try {
      await page.keyboard.press(OPEN_KEYS[key])
    } catch {
      return null
    }
    return waitPanelSettled(page, baseline)
  }
  // NSelect: naive-ui hangs its open handler on the INNER selection
  // element — a root-level click never reaches it (probe-verified)
  if (component === 'NSelect' && testid && !OPEN_CLICKS[key]) {
    const ok = await clickByTestid(page, `[data-testid="${testid}"] .n-base-selection`)
    return ok ? waitPanelSettled(page, baseline) : null
  }
  // curated chains: panel keys whose OPENER differs, prefix clicks.
  // For an NSelect key the chain opens the CONTAINING surface — the
  // select's own menu still needs the inner-element click after it
  const chain = OPEN_CLICKS[key] ?? null
  if (chain) {
    let proof = null
    for (const step of chain) {
      if (typeof step === 'object' && step.fill) {
        const field = page.locator(`[data-testid="${step.fill}"]`).first()
        if (!(await field.count())) return null
        await field.fill(step.value)
        await field.press('Enter')
        await field.blur()
        await page.waitForTimeout(400) // the applied filter reaches the route and the bar
        baseline = await page.evaluate(PANEL_BASELINE_JS).catch(() => [])
        continue
      }
      const sel = typeof step === 'string' ? `[data-testid="${step}"]` : `[data-testid^="${step.prefix}"]`
      const ok = await clickByTestid(page, sel)
      if (!ok) return null
      proof = await waitPanelSettled(page, baseline)
      baseline = await page.evaluate(PANEL_BASELINE_JS).catch(() => [])
    }
    if (component === 'NSelect' && testid) {
      const ok = await clickByTestid(page, `[data-testid="${testid}"] .n-base-selection`)
      if (!ok) return null
      proof = await waitPanelSettled(page, baseline)
    }
    return proof
  }
  if (testid) {
    const ok = await clickByTestid(page, `[data-testid="${testid}"]`)
    return ok ? waitPanelSettled(page, baseline) : null
  }
  return null
}

async function closePanels(page) {
  await page.keyboard.press('Escape')
  await page.waitForTimeout(220)
  const open = await page.evaluate(`document.querySelectorAll('${OPEN_ANY_SEL}').length`)
  if (open > 0) {
    await page.mouse.click(6, 6)
    await page.waitForTimeout(220)
  }
}

// the state cells (empty/error/not-found/loading) — the fable
// sweep's fixture-honesty law: intercept the named feeds, serve the
// documented envelope; the manifest records the method. A fixture
// must intercept EVERY feed the surface reads for the pictured
// state (W2b-4's lesson: the cases list was empty but the count
// strip still read the real Σ 21 — the counters feed is a separate
// request the old intercept never covered)
const emptyEnvelope = { data: [], page: { limit: 50, offset: 0, total: 0 } }
const json = (status, body) => ({
  status,
  contentType: 'application/json',
  body: JSON.stringify(body),
})
// W2b-12: a loading feed that answers after a fixed delay RACES the
// capture (the light cell shot skeletons, the dark one the loaded
// tree). The feed now NEVER answers — the handler's pending promise
// dies with the page at cell end, and the pass below waits for the
// skeleton's own visibility as the readiness signal. Both themes
// then capture the same deterministic mid-load.
const hangForever = () => new Promise(() => {})

const STATE_CELLS = (ent) => {
  const P = (p) => `/spaces/${ent.space}/projects/${ent.project}${p}`
  return [
    {
      name: 'testruns-empty', state: 'empty', path: P('/testruns'), fixture: 'route-intercept',
      async setup(page) {
        await page.route(/\/api\/v1\/projects\/[^/]+\/testruns\?/, (r) => r.fulfill(json(200, emptyEnvelope)))
      },
    },
    {
      name: 'cases-empty', state: 'empty', path: P('/testcases'), fixture: 'route-intercept',
      async setup(page) {
        await page.route(/\/api\/v1\/projects\/[^/]+\/testcases\?/, (r) => r.fulfill(json(200, emptyEnvelope)))
        // the count strip reads the SERVER-side histogram (add-web-scale:
        // true totals, never the loaded window's sums) off its OWN feed —
        // leaving it live kept "Σ 21" above "No cases yet" (W2b-4). The
        // honest all-empty histogram: zeros, so the strip reads zeros or
        // drops out entirely (its v-if is on the total)
        await page.route(/\/api\/v1\/projects\/[^/]+\/testcases\/counters/, (r) =>
          r.fulfill(json(200, { data: { failed: 0, broken: 0, passed: 0, skipped: 0, unknown: 0, total: 0 } })))
      },
    },
    {
      name: 'defects-outage', state: 'error', path: P('/defects'), fixture: 'route-intercept',
      async setup(page) {
        await page.route(/\/api\/v1\/projects\/[^/]+\/triage\/queue/, (r) =>
          r.fulfill(json(500, { status: 500, error: 'internal', message: 'simulated outage (audit fixture)' })))
      },
    },
    {
      name: 'registry-empty', state: 'empty', path: P('/defects'), fixture: 'route-intercept',
      async setup(page) {
        await page.route(/\/api\/v1\/projects\/[^/]+\/triage\/queue/, (r) => r.fulfill(json(200, emptyEnvelope)))
        await page.route(/\/api\/v1\/projects\/[^/]+\/defects\?/, (r) => r.fulfill(json(200, emptyEnvelope)))
        await page.route(/\/api\/v1\/projects\/[^/]+\/mutes\?/, (r) => r.fulfill(json(200, emptyEnvelope)))
      },
    },
    {
      name: 'report-notfound', state: 'notfound', path: P('/testruns/run_01AUDIT00NOTFOUND00/report'),
    },
    {
      name: 'case-notfound', state: 'notfound', path: P('/testcases/c1049auditmissingxx'),
    },
    { name: 'not-found-route', state: 'notfound', path: '/zz-not-a-route-audit' },
    {
      name: 'testruns-loading', state: 'loading', path: P('/testruns'), fixture: 'route-intercept',
      ready: '.skel', // the list's own skeleton — nothing looser (a
      // transient shell .skel elsewhere once satisfied a comma-OR and
      // the dark report cell shot a DIFFERENT stage than light)
      async setup(page) {
        await page.route(/\/api\/v1\/projects\/[^/]+\/testruns\?/, hangForever)
      },
    },
    {
      name: 'report-loading', state: 'loading', path: P(`/testruns/${ent.run}/report`), fixture: 'route-intercept',
      ready: '[data-testid="report-tree-loading"]', // the tree's OWN
      // skeleton (tree-skel — probe-verified; .rp-skelrows belongs to
      // other panes and never matched) — never the earlier 'Opening…'
      // stage, never the loaded tree
      async setup(page) {
        await page.route(/\/api\/v1\/projects\/[^/]+\/testruns\/[^/]+\/(tree|results)/, hangForever)
      },
    },
    // the toast state: the defect action bar's T1 transition — the
    // app's flagship toast (the deferred-commit + true-Undo contract,
    // an actionable 8s TTL). The old fixture clicked a COPY button, but
    // the copy law NEVER toasts (TorCopyButton §4.2: announce to the
    // live region, swap its own label — no toast, ever), so the cell
    // captured an empty stack (W2b-2). The transition POST is answered
    // locally: the toast fires at defer time, before any request — and
    // the shared demo's defect state never actually moves.
    {
      name: 'toast-undo', state: 'toast', path: ent.defect ? P(`/defects/${ent.defect}`) : P('/defects'), fixture: 'action+route-intercept',
      async setup(page) {
        await page.route(/\/api\/v1\/projects\/[^/]+\/defects\/[^/]+\/transition/, (r) =>
          r.fulfill(json(200, { data: { state: 'known' } })))
      },
      async action(page) {
        // the primary T1 intent per state: new→known, known→fixed,
        // fixed→verified, invalid→new (verified→known is T2 — an armed
        // strip, no toast; the demo queue seeds 'new' defects)
        const sel = '[data-testid="action-known"], [data-testid="action-fixed"], [data-testid="action-verified"], [data-testid="action-new"]'
        try {
          await page.waitForSelector(sel, { state: 'visible', timeout: 4000 })
          await page.click(sel, { timeout: 2500 })
          // the physical click leaves the pointer OVER the button — its
          // hover pre-hint popover then overprints the tabs for the
          // whole capture; move away so the cell shows the surface, not
          // the hover state
          await page.mouse.move(4, 4)
          // DURING the toast's lifetime, never after: the stack's own
          // visibility is the readiness signal (the old capture ran
          // measurements + axe first and shot the dismissal)
          await page.waitForSelector('[data-testid="toast"]', { state: 'visible', timeout: 4000 })
          await page.waitForTimeout(350) // the enter motion settles
          return 'toast visible (T1 transition fired)'
        } catch (e) {
          return String(e).includes('toast') ? 'transition clicked but no toast appeared' : 'no T1 transition trigger on the fixture route'
        }
      },
      async cleanup(page) {
        // cancel the deferred transition BEFORE the page closes: the
        // engine FLUSHES pending actions on pagehide, and a closing
        // page's route intercept can die before that flush lands (a
        // probe run leaked a real new→known transition onto the demo
        // exactly this way). Undo is the honest path — revert local
        // state, send NOTHING
        // THE CLEANUP WARNS (the review's fix 4): a swallowed failure with
        // the toast still up risks the transition committing — log it loudly
        // (axe can outlive the 8s TTL; the expired-toast case is benign)
        await page.click('[data-testid="toast-action-undo"]', { timeout: 2000 }).catch(() => {
          const still = page.locator('[data-testid="toast-action-undo"]')
          void still.count().then((n) => { if (n > 0) console.warn(`audit: UNDO CLEANUP MISSED — the toast survived on ${page.url()} (check the demo defect's state)`) })
        })
      },
    },
  ]
}

// the role cells: /api/v1/me intercepted to a plain user (non-admin)
// + the admin plane answering 403 — the app's TRUE rendering for that
// wire shape (fixture honesty; recorded as role-intercept)
const NON_ADMIN_ME = {
  data: {
    id: 'usr_audit_probe', kind: 'user', name: 'Audit Probe (non-admin)',
    user: { id: 'usr_audit_probe', login: 'audit-probe', name: 'Audit Probe', is_admin: false },
    global_admin: false, scopes: ['projects:read', 'testruns:read', 'testruns:write', 'defects:read'],
  },
}
const ROLE_SURFACES = () => [
  { name: 'storage', path: '/storage' },
  { name: 'settings-global-general', path: '/settings?scope=global&section=general' },
  { name: 'settings-global-spaces', path: '/settings?scope=global&section=spaces' },
  { name: 'settings-global-virtual-projects', path: '/settings?scope=global&section=virtual-projects' },
]
const ROLE_ACCOUNT_SURFACES = PREFS_ACCOUNT.map((s) => ({
  name: `preferences-${s}`,
  path: `/preferences/${s}`,
}))

/** THE ROLE FIXTURE'S MATCHERS (the harness fix lane, fix 1 — the
 *  wave-6 dark-role attribution). EXACT, because the old single
 *  /\/api\/v1\/me\b/ was not: `\b` sits between `me` and `/`, so it
 *  over-matched EVERY /me/* feed — /me/prefs answered with the PROFILE.
 *  prefs.ts hydrate() then threw on the non-iterable body (`for…of
 *  res.data`), the store sat offline, the probe's mirror stayed EMPTY
 *  → theme=system → LIGHT in headless Chromium (the legacy localStorage
 *  pins never reach a role page's theme: the app reads bootPrefValue
 *  from the OWNER bucket, and this fixture flips the owner to
 *  user:usr_audit_probe). Proof: every dark role PNG at 820/1440 was
 *  byte-identical (md5) to its light twin — 14/14 in e3-defects-after.
 *  unroute() compares a regexp's source+flags (Playwright 1.64), so
 *  route and unroute share these constants.
 *  - /me alone: identity. nav-badges, tokens, notifications keep their
 *    REAL shapes (the demo principal's read-only feeds) instead of a
 *    profile JSON pretending to be a list.
 *  - /me/prefs (and /prefs/*): the probe's WHOLE prefs plane. */
const ROLE_ME_URL = /\/api\/v1\/me(?:[?#]|$)/
const ROLE_PREFS_URL = /\/api\/v1\/me\/prefs(?:[\/?#]|$)/
const ROLE_ADMIN_URL = /\/api\/v1\/admin\//

/** Apply the role fixture: identity + prefs + (optionally) the admin
 *  403. `theme` is the context's pinned theme — the sweep's own law.
 *
 *  WHY THE PREFS INTERCEPT IS THE FIX (and neither of the two obvious
 *  candidates is): the demo answers GET /api/v1/me/prefs with `[]`
 *  (verified live). With a precise /me route alone, prefs.ts hydrate()
 *  runs to completion for the probe owner and its FIRST-SYNC ADOPT
 *  (rule 3: server-lacking + never synced → push) PUTs the seeded
 *  theme under the REAL session — a mutation of the demo account.
 *  Before this fix that was prevented only by the regex accident
 *  above throwing before the push. Neither candidate closes it:
 *  - a seeded probe bucket WITHOUT syncedAt IS the rule-3 push; WITH
 *    syncedAt it is a rule-4 DELETION the moment the server lacks the
 *    key (the pin evaporates on hydrate);
 *  - page.emulateMedia({colorScheme}) only re-themes a `system` mode
 *    (the store still says system) and leaves the push untouched.
 *  So the fixture owns the plane outright:
 *  - GET /me/prefs answers the pinned theme as the probe's ONE server
 *    row → hydration rule 2 (server wins) lands the pin through the
 *    app's own path. No emulateMedia (it only re-themes a `system`
 *    mode and leaves the push untouched).
 *  - every write (PUT, DELETE, import, export) is fulfilled LOCALLY →
 *    the probe can never reach the demo's prefs, by construction.
 *  PLUS the probe owner's bucket is SEEDED by the context's init script
 *  (see addInitScript below): the intercept alone is not enough on the
 *  FIRST role page per context — the empty-bucket boot flip-flop writes
 *  `theme: system` back as a pending user pick, and rule 1 (pending
 *  wins) makes it beat the fixture's dark row. Seed + intercept are a
 *  pair: the seed alone is a rule-3 push to the REAL demo; the
 *  intercept alone loses the first page to rule 1.
 *  The `local → store` watcher in useTheme still re-sets the theme after
 *  a real change — a PUT the fixture answers locally; expected. */
async function applyRoleFixture(page, adminPlane403, theme) {
  await page.route(ROLE_ME_URL, (r) => r.fulfill(json(200, NON_ADMIN_ME)))
  await page.route(ROLE_PREFS_URL, (r) => {
    const req = r.request()
    const isPrefsRead = req.method() === 'GET' && /\/api\/v1\/me\/prefs(?:[?#]|$)/.test(req.url())
    if (isPrefsRead) return r.fulfill(json(200, { data: [{ key: 'theme', value: theme }] }))
    return r.fulfill(json(200, { data: { ok: true, fixture: 'role-intercept (answered locally — never the demo)' } }))
  })
  if (adminPlane403) {
    await page.route(ROLE_ADMIN_URL, (r) =>
      r.fulfill(json(403, { status: 403, error: 'forbidden', message: 'admin plane only (audit role fixture)' })))
  }
}
const ROLE_FIXTURE_DETAIL = (adminPlane403, theme) => [
  'GET /api/v1/me → the non-admin user (exact matcher)',
  `GET /api/v1/me/prefs → { theme: ${theme} } (the pin lands through hydration rule 2)`,
  'PUT/DELETE /api/v1/me/prefs, /prefs/import, /prefs/export → fulfilled locally (the demo is never written)',
  ...(adminPlane403 ? ['/api/v1/admin/* → 403'] : []),
]

// ── the run ─────────────────────────────────────────────────────────

const startedAt = new Date().toISOString()
console.log(`audit: run ${runId} → ${relative(ROOT, outDir)} (base ${base})`)

const routeRecords = scanRoutes()
const ent = planOnly ? {} : await resolveEntities()
// THE SEED GATES ON THE SCALE PHASE (the review's fix 1): any invocation
// that isn't --plan used to mutate the demo — a typo'd flag or a scoped
// --phases run that never touches the runs-scale cell seeded anyway
// (the reviewer's own --help triggered it). Now only a run that will
// actually shoot the scale cells pays the seeding cost.
//
// FIX 0 (the harness fix lane — a BLOCKING defect at HEAD): the gate
// below is the first non---plan use of wantPhase, and the phase
// constants lived 79 lines FURTHER DOWN (the resume block) — a `const`
// in its temporal dead zone. Every real (non---plan) invocation of the
// sweep threw `Cannot access 'wantPhase' before initialization` before
// opening a browser, from cae586df (01:41) on. The constants only
// depend on phasesWanted (CLI scope, top of file), so they move ABOVE
// their first use.
const PHASES = ['base', 'styleguide', 'open', 'hover', 'state', 'role', 'scale', 'focus']
const activePhases = phasesWanted.length ? phasesWanted : PHASES
const wantPhase = (p) => activePhases.includes(p)
if (!planOnly && wantPhase('scale')) await ensureRunsScale(ent)

// materialize + route check
const cells = []
const routesCheck = { inventory: [], skipped: { ...ROUTE_SKIPS }, failures: [], check: 'pass' }
for (const rec of routeRecords) {
  if (ROUTE_SKIPS[rec.name]) {
    routesCheck.inventory.push({ record: rec.name, path: rec.path, view: rec.view, skipped: ROUTE_SKIPS[rec.name] })
    continue
  }
  if (rec.name === 'compare-mode') {
    const ms = materialize(rec, ent)
    if (!ms.length) {
      routesCheck.skipped[rec.name] = entitySkipReason(rec, ent) ?? 'no materializable cell'
      routesCheck.inventory.push({ record: rec.name, path: rec.path, view: rec.view, skipped: routesCheck.skipped[rec.name] })
      continue
    }
    for (const mcell of ms) {
      cells.push({ kind: 'base', ...mcell, record: rec.name })
      routesCheck.inventory.push({ record: rec.name, path: rec.path, view: rec.view, cell: mcell.name })
    }
    continue
  }
  const ms = materialize(rec, ent)
  if (!ms.length) {
    const reason = entitySkipReason(rec)
    if (reason) {
      routesCheck.skipped[rec.name] = reason
      routesCheck.inventory.push({ record: rec.name, path: rec.path, view: rec.view, skipped: reason })
    } else {
      routesCheck.failures.push(`${rec.name} (${rec.path}) — no materializer (add one or a skip reason)`)
    }
    continue
  }
  for (const mcell of ms) {
    cells.push({ kind: 'base', ...mcell, record: rec.name })
    routesCheck.inventory.push({ record: rec.name, path: rec.path, view: rec.view, cell: mcell.name })
  }
}
// the styleguide section cells (the hidden surface, ?s= per section)
for (const s of STYLEGUIDE_SECTIONS) {
  cells.push({ kind: 'styleguide', name: `sg-${s.toLowerCase()}`, path: `/_styleguide?s=${s}`, record: 'styleguide' })
}
// the signed-in (non-admin user) preferences account cells
for (const s of ROLE_ACCOUNT_SURFACES) {
  cells.push({ kind: 'role', role: 'user', ...s, record: 'preferences' })
}

const filteredCells = filter ? cells.filter((c) => c.name.includes(filter)) : cells

console.log(`audit: ${routeRecords.length} route records → ${cells.length} base/styleguide/role cells (${filteredCells.length} after filter)`)

// the trigger inventory
const inventory = buildTriggerInventory(routeRecords, cells)
writeFileSync(
  join(outDir, 'inventory.json'),
  JSON.stringify({ routes: routesCheck.inventory, triggers: inventory }, null, 2),
)
console.log(`audit: ${inventory.length} triggers in the source inventory`)

if (planOnly) {
  for (const t of inventory) {
    console.log(`  ${t.component.padEnd(15)} ${t.key}  ← ${t.file.replace(/^web\/src\//, '')}:${t.line}${t.routes.length ? '' : '  [NO ROUTE]'}`)
  }
  process.exit(0)
}

// resume support: existing screenshots are skipped and their cells
// re-used — a prior manifest.json in the run dir seeds this process's
// cells + captured map, so a resume MERGES instead of overwriting
const doneFiles = new Set(
  readdirSync(outDir)
    .filter((f) => f.endsWith('.png'))
    .map((f) => f.replace(/\.png$/, '')),
)
const seededCells = new Map()

const manifest = {
  run: { id: runId, startedAt, base, gitHead, quick, args: argv.join(' ') },
  matrix: { viewports: VIEWPORTS.map((v) => v.w), themes: THEMES, roles: ['admin', 'non-admin(user)'] },
  cells: [],
  routes: routesCheck,
  triggers: null,
}

// per-trigger accounting
const captured = {} // key → [cellIds]
const missingOn = {} // key → [route names tried]
const runtimeOnly = []
try {
  const prior = JSON.parse(readFileSync(join(outDir, 'manifest.json'), 'utf8'))
  for (const c of prior.cells ?? []) if (c.id && !c.error) {
    // sanitize ids/files from earlier passes (nested open-* PNGs) so
    // seeding, resume and the reconciliation agree with disk
    c.id = safeStem(c.id)
    if (c.file) c.file = safeStem(c.file)
    seededCells.set(c.id, c)
  }
  for (const [k, v] of Object.entries(prior.triggers?.captured ?? {})) captured[k] = v
  if (seededCells.size) console.log(`audit: resume — ${seededCells.size} prior cells, ${doneFiles.size} PNGs kept`)
} catch {
  /* no prior manifest — fresh run */
}
const noteCapture = (key, cellId) => {
  const list = captured[key] ?? []
  list.push(cellId)
  captured[key] = list
}

// axe source (injected per page, once) — pnpm nests the dep under
// .pnpm; try the direct layout, the nested layout, then the store
const axePath = [
  join(WEB, 'node_modules', 'axe-core', 'axe.min.js'),
  join(WEB, 'node_modules', '@axe-core', 'playwright', 'node_modules', 'axe-core', 'axe.min.js'),
  ...readdirSync(join(WEB, 'node_modules', '.pnpm'))
    .filter((d) => d.startsWith('axe-core@'))
    .map((d) => join(WEB, 'node_modules', '.pnpm', d, 'node_modules', 'axe-core', 'axe.min.js')),
].find((p) => existsSync(p))
if (!axePath) console.log('audit: WARNING — axe-core not found under web/node_modules; contrast cells will record axeSkipped')

const browser = await chromium.launch()
let n = 0
const t0 = Date.now()

/** one capture → returns the cell record (measurements included) */
async function captureCell(page, cell, vp, theme, extra = {}) {
  const file = safeStem(`${cell.kind}-${cell.name}-${theme}-${vp.w}`)
  const seeded = seededCells.get(file)
  if (seeded && doneFiles.has(file)) {
    manifest.cells.push(seeded)
    return seeded
  }
  const rec = {
    id: file, kind: cell.kind, route: cell.name, record: cell.record ?? null,
    path: cell.path, theme, viewport: vp.w, role: cell.role ?? 'admin',
    clicks: cell.clicks ?? undefined, fixture: cell.fixture,
    file: `${file}.png`,
    measurements: {}, triggersSeen: [],
  }
  if (extra.role) rec.role = extra.role
  try {
    await page.goto(base + cell.path, { waitUntil: 'load', timeout: 30000 })
    await settle(page)
    for (const tid of cell.clicks ?? []) {
      const sel = `[data-testid="${tid}"]`
      await page.waitForSelector(`${sel}:not([disabled])`, { state: 'visible', timeout: 8000 })
      await page.click(sel, { timeout: 4000 })
      await page.waitForTimeout(600)
    }
    if (extra.beforeShot) await extra.beforeShot(page)
    const m = await page.evaluate(MEASURE_JS)
    rec.measurements = {
      scrollWidth: m.scrollWidth,
      viewportWidth: vp.w,
      scrollGate: m.scrollWidth <= vp.w ? 'pass' : 'fail',
      minFontPx: m.minFontPx,
      minFontExample: m.minFontExample,
      smallInteractive: m.smallInteractive,
      pointer: m.pointer,
    }
    if (m.panel) rec.measurements.panel = m.panel
    if (m.triggersSeen) rec.triggersSeen = m.triggersSeen
    for (const k of m.triggersSeen ?? []) {
      if (k.startsWith('aria:')) runtimeOnlyPush(rec.id, k)
    }
    if (extra.wantAxe !== false) await applyAxe(rec, page)
    await page.screenshot({ path: join(outDir, rec.file), fullPage: false })
    n++
    if (n % 25 === 0) {
      writeManifest()
      console.log(`audit: ${n} cells (${Math.round((Date.now() - t0) / 1000)}s) — checkpoint written`)
    }
  } catch (err) {
    rec.error = String(err).slice(0, 200)
    console.log(`audit: ${file} FAILED: ${rec.error}`)
  }
  manifest.cells.push(rec)
  return rec
}

const runtimeOnlySet = new Set()
async function runtimeOnlyPush(cellId, key) {
  const id = `${cellId}|${key}`
  if (runtimeOnlySet.has(id)) return
  runtimeOnlySet.add(id)
  runtimeOnly.push({ cell: cellId, key })
}

/** axe result → cell record: a timeout/error (or axe missing) is
 *  RECORDED as axeSkipped — never a false-clean violations list */
async function applyAxe(rec, page) {
  if (!axePath) {
    rec.measurements.axeSkipped = 'axe-core not found under web/node_modules — contrast NOT verified'
    return
  }
  const axe = await runAxeContrast(page)
  if (axe.axeSkipped) rec.measurements.axeSkipped = axe.axeSkipped
  else rec.measurements.axeColorContrast = axe
}

function writeManifest() {
  manifest.run.finishedAt = new Date().toISOString()
  manifest.cellsWritten = manifest.cells.length
  // the run summary: the REAL on-disk artifact count (recursive) and
  // the axe-skip count — a skip is data, never a clean result
  manifest.run.pngsOnDisk = countPngsOnDisk()
  manifest.run.axeSkippedCount = manifest.cells.filter((c) => c.measurements?.axeSkipped).length
  writeFileSync(join(outDir, 'manifest.json'), JSON.stringify(manifest, null, 2))
}

/** the real PNG count — recursive, post-flatten */
function countPngsOnDisk() {
  let n = 0
  const walk = (d) => {
    for (const e of readdirSync(d, { withFileTypes: true })) {
      const p = join(d, e.name)
      if (e.isDirectory()) walk(p)
      else if (e.name.endsWith('.png')) n++
    }
  }
  try {
    walk(outDir)
  } catch {
    /* dir not readable */
  }
  return n
}

// contexts per theme (the fable lesson: the init script is per-context)
for (const theme of THEMES) {
  for (const vp of VIEWPORTS) {
    // THE TOUCH EMULATION (finding 1): 390 is a phone — hasTouch +
    // isMobile make @media (pointer: coarse) TRUE, so the <44px
    // coarse-pointer measurement runs against the CSS a phone gets;
    // 820/1440 stay fine-pointer. MEASURE_JS records the pointer
    // class per cell as the evidence
    const ctx = await browser.newContext({
      viewport: { width: vp.w, height: vp.h },
      ...(vp.touch ? { hasTouch: true, isMobile: true } : {}),
    })
    await ctx.addInitScript(
      (t) => {
        localStorage.setItem('theme', t)
        localStorage.setItem('testorama.theme', t)
        // THE PROBE OWNER'S BUCKET (fix 1, part 2 — the seed): the role
        // fixture flips the prefs owner to user:usr_audit_probe. Without
        // a bucket for it, the FIRST role page per context boot-flips:
        // useTheme.connect() reads the `local` bucket (dark), then
        // resolveOwner mirrors the EMPTY probe bucket → the store→mode
        // watcher flips dark→system → the mode→store watcher writes
        // `theme: system` back AS A USER PICK, pending (hydration in
        // flight) → hydrate's rule 1 (pending wins) pushes it and IGNORES
        // the fixture's dark row. Measured live on /storage: data-theme
        // =light, bucket {theme:"system", pending:{theme:true}}, two
        // PUTs (only the write intercept kept them off the demo). A seeded
        // bucket makes mirrorBucket yield the pin → no flip, no pending
        // write, rule 2 lands it, firstSignIn is false (no seedFromLocal
        // cross-talk). Re-run on every navigation: each page is a fresh
        // probe. Harmless on non-role pages — only the role pages (and,
        // via the owner pointer, the pages after them) ever read it, and
        // it carries the context's own theme.
        localStorage.setItem(
          'testorama.prefs.v1:user:usr_audit_probe',
          JSON.stringify({ v: 1, values: { theme: t }, pending: {} }),
        )
      },
      theme,
    )
    const page = await ctx.newPage()
    try {
      await page.addInitScript({ path: axePath }) // axe available on every page
    } catch {
      /* axe optional — cells record axeSkipped */
    }

    // ── base + styleguide cells ──
    for (const cell of filteredCells) {
      if (cell.kind === 'base' && wantPhase('base')) {
        await captureCell(page, cell, vp, theme)
      } else if (cell.kind === 'styleguide' && wantPhase('styleguide')) {
        await captureCell(page, cell, vp, theme)
      }
    }

    // ── the open-state pass: every trigger attributed to this route ──
    // (deduped per theme×viewport: one capture per trigger is the
    // evidence; re-opening a shell trigger on every route cell only
    // burns wall clock — the resume ledger already keys the PNG name)
    if (wantPhase('open') || wantPhase('hover')) {
      const openedThisPass = new Set()
      // which triggers may appear on which cell-name (route
      // attribution). Styleguide SECTION cells scope their attempts to
      // the section's own file (?s=); the ROLE cells (the signed-in
      // user fixture) carry the preferences-account triggers.
      const cellRecords = filteredCells.filter((c) => c.kind === 'base' || c.kind === 'styleguide' || c.kind === 'role')
      for (const cell of cellRecords) {
        const recName = cell.record
        let onRoute = inventory.filter(
          (t) =>
            !TRIGGER_SKIPS[t.key] &&
            !CAPTURED_BY_URL[t.key] &&
            (t.testid || OPEN_CLICKS[t.key] || OPEN_KEYS[t.key]) &&
            (t.routes.includes(recName) || t.routes.includes('__shell__')),
        )
        if (cell.kind === 'styleguide') {
          const sec = /\?s=([A-Za-z]+)/.exec(cell.path)?.[1]
          onRoute = onRoute.filter((t) => !sec || t.file.includes(`/sections/${sec}.vue`))
        }
        if (!onRoute.length) continue
        if (cell.kind === 'role') {
          // the user fixture must be active for the account surfaces
          await applyRoleFixture(page, !cell.path.startsWith('/preferences'), theme).catch(() => {})
        }
        await page.goto(base + cell.path, { waitUntil: 'load', timeout: 30000 }).catch(() => {})
        await settle(page)
        // a chain that typed into the page leaves it changed: the next
        // trigger starts on a fresh load of the cell
        let typed = false
        const reload = async () => {
          typed = false
          await page.goto(base + cell.path, { waitUntil: 'load', timeout: 30000 }).catch(() => {})
          await settle(page)
        }
        for (const t of onRoute) {
          if (typed) await reload()
          const gate = WIDTH_GATE[t.key]
          if (gate && !gate.includes(vp.w)) continue
          const resumeId = safeStem(`open-${t.key}-${theme}-${vp.w}`)
          if (doneFiles.has(resumeId)) {
            noteCapture(t.key, `${resumeId} (resumed)`)
            continue
          }
          if (openedThisPass.has(t.key)) continue // captured on an earlier cell this pass
          // BASELINE (finding 5): the panels visible BEFORE the click —
          // the measurement below takes the panel that APPEARED, so a
          // pre-existing dialog or persistent overlay never counts as
          // this trigger's panel
          const baseline = new Set(await page.evaluate(PANEL_BASELINE_JS).catch(() => []))
          typed = Boolean(OPEN_CLICKS[t.key]?.some((step) => step.fill))
          const settle = await clickTrigger(page, t.key, t.testid, t.component, baseline)
          if (!settle) {
            const misses = missingOn[t.key] ?? []
            misses.push(cell.name)
            missingOn[t.key] = misses
            continue
          }
          // no timer here any more (fix 3): clickTrigger returned once the
          // fresh panel held its height with no open motion running on it
          // or its mask — the proof is data
          const m = await page.evaluate(MEASURE_JS)
          const fresh = (m.panels ?? []).filter((p) => !baseline.has(p.sig))
          const panel = fresh.length ? fresh[fresh.length - 1] : null
          const panelOpen = Boolean(panel)
          const file = safeStem(`open-${t.key}-${theme}-${vp.w}`)
          const rec = {
            id: file, kind: 'open', route: cell.name, record: recName, trigger: t.key,
            component: t.component, path: cell.path, theme, viewport: vp.w,
            file: `${file}.png`,
            measurements: {
              scrollWidth: m.scrollWidth, viewportWidth: vp.w,
              scrollGate: m.scrollWidth <= vp.w ? 'pass' : 'fail',
              minFontPx: m.minFontPx, minFontExample: m.minFontExample,
              smallInteractive: m.smallInteractive,
              panelWidthRatio: panel ? Math.round((panel.w / vp.w) * 1000) / 1000 : null,
              panelSig: panel ? panel.sig : null,
              pointer: m.pointer,
              panelSettle: settle,
            },
            triggersSeen: m.triggersSeen ?? [],
          }
          if (panel) rec.measurements.panel = { w: panel.w, h: panel.h }
          await applyAxe(rec, page)
          try {
            await page.screenshot({ path: join(outDir, rec.file), fullPage: false })
            manifest.cells.push(rec)
            if (panelOpen || t.component === 'TorToolbarMore' || t.component === 'NSelect') {
              noteCapture(t.key, file)
              openedThisPass.add(t.key)
            } else {
              // clicked but no panel measured — ambiguous, count it
              // captured only when aria says expanded
              const expanded = await page
                .evaluate(`!!document.querySelector('[data-testid="${t.testid}"][aria-expanded="true"]')`)
                .catch(() => false)
              if (expanded) {
                noteCapture(t.key, file)
                openedThisPass.add(t.key)
              } else {
                const misses = missingOn[t.key] ?? []
                misses.push(`${cell.name} (clicked, no panel)`)
                missingOn[t.key] = misses
              }
            }
            n++
          } catch (err) {
            rec.error = String(err).slice(0, 200)
            manifest.cells.push(rec)
          }
          await closePanels(page)
        }
        if (cell.kind === 'role') {
          // the fixture must not leak into the next cell's feeds (the
          // scale + focus phases reuse this page) — every matcher the
          // fixture registered, by the SAME constants (unroute compares
          // a regexp's source+flags)
          await page.unroute(ROLE_ME_URL).catch(() => {})
          await page.unroute(ROLE_PREFS_URL).catch(() => {})
          await page.unroute(ROLE_ADMIN_URL).catch(() => {})
        }
      }

      // ── the hover pass (desktop widths only — NEVER at 390) ──
      if (wantPhase('hover') && HOVER_WIDTHS.includes(vp.w)) {
        const hovers = inventory.filter((t) => t.hover && t.testid && !TRIGGER_SKIPS[t.key])
        for (const t of hovers) {
          const file = safeStem(`hover-${t.key}-${theme}-${vp.w}`)
          if (doneFiles.has(file)) {
            noteCapture(t.key, `${file} (resumed)`)
            continue
          }
          // find the route cell where this trigger lives
          const host = filteredCells.find(
            (c) => c.kind === 'base' && (t.routes.includes(c.record) || t.routes.includes('__shell__')),
          )
          if (!host) continue
          await page.goto(base + host.path, { waitUntil: 'load', timeout: 30000 }).catch(() => {})
          await settle(page)
          const sel = `[data-testid="${t.testid}"]`
          try {
            await page.waitForSelector(sel, { state: 'visible', timeout: 1500 })
            // baseline here too: the panel that APPEARED on the hover,
            // never a pre-existing overlay
            const baseline = new Set(await page.evaluate(PANEL_BASELINE_JS).catch(() => []))
            await page.hover(sel, { timeout: 2000 })
            await page.waitForTimeout(600) // the 300ms hover-in + paint
            const m = await page.evaluate(MEASURE_JS)
            const fresh = (m.panels ?? []).filter((p) => !baseline.has(p.sig))
            const panel = fresh.length ? fresh[fresh.length - 1] : null
            const rec = {
              id: file, kind: 'hover', route: host.name, record: host.record, trigger: t.key,
              path: host.path, theme, viewport: vp.w, file: `${file}.png`,
              measurements: {
                scrollWidth: m.scrollWidth, viewportWidth: vp.w,
                scrollGate: m.scrollWidth <= vp.w ? 'pass' : 'fail',
                minFontPx: m.minFontPx, minFontExample: m.minFontExample,
                smallInteractive: m.smallInteractive,
                panelWidthRatio: panel ? Math.round((panel.w / vp.w) * 1000) / 1000 : null,
                pointer: m.pointer,
              },
              triggersSeen: m.triggersSeen ?? [],
            }
            await page.screenshot({ path: join(outDir, rec.file), fullPage: false })
            manifest.cells.push(rec)
            if (panel) noteCapture(t.key, file)
            n++
          } catch {
            const misses = missingOn[t.key] ?? []
            misses.push(`${host.name} (hover: not visible)`)
            missingOn[t.key] = misses
          }
        }
      }
    }

    // ── the state cells (390 only — states are copy/layout surfaces;
    //    both themes for the contrast pair) ──
    if (wantPhase('state') && vp.w === 390) {
      for (const s of STATE_CELLS(ent)) {
        const file = safeStem(`state-${s.name}-${s.state}-${theme}-${vp.w}`)
        if (doneFiles.has(file)) continue
        const spage = await ctx.newPage()
        try {
          if (s.setup) await s.setup(spage)
          await spage.goto(base + s.path, { waitUntil: 'load', timeout: 30000 })
          if (s.state === 'loading') {
            // W2b-12: deterministic mid-load — the cell's OWN skeleton
            // is the readiness signal for BOTH themes (the feeds hang
            // forever; the old fixed 900ms raced the load, and a loose
            // comma-OR selector once let the dark cell shoot a whole
            // different stage). A readiness that never appears is an
            // ERROR cell — never a silently different state
            const ready = s.ready ?? '.skel, .rp-skelrows'
            try {
              await spage.waitForSelector(ready, { state: 'visible', timeout: 12000 })
            } catch {
              throw new Error(`loading readiness (${ready}) never appeared — refusing to shoot an unverified state`)
            }
            await spage.waitForTimeout(400)
          } else {
            await settle(spage, 1100)
          }
          let actionNote = null
          if (s.action) {
            actionNote = await s.action(spage)
          }
          const m = await spage.evaluate(MEASURE_JS)
          const rec = {
            id: file, kind: 'state', route: s.name, state: s.state, path: s.path,
            theme, viewport: vp.w, fixture: s.fixture ?? 'real-url',
            file: `${file}.png`,
            measurements: {
              scrollWidth: m.scrollWidth, viewportWidth: vp.w,
              scrollGate: m.scrollWidth <= vp.w ? 'pass' : 'fail',
              minFontPx: m.minFontPx, minFontExample: m.minFontExample,
              smallInteractive: m.smallInteractive,
              pointer: m.pointer,
            },
            triggersSeen: m.triggersSeen ?? [],
            actionNote,
          }
          // W2b-2: an ACTION cell shoots DURING its subject's lifetime —
          // the screenshot lands between the measurement and axe (axe
          // can outlive an 8s toast; the PNG is the evidence). Every
          // other cell keeps the old order (axe, then shot)
          if (actionNote) await spage.screenshot({ path: join(outDir, rec.file), fullPage: false })
          if (s.state !== 'loading') await applyAxe(rec, spage)
          if (!actionNote) await spage.screenshot({ path: join(outDir, rec.file), fullPage: false })
          if (s.cleanup) await s.cleanup(spage).catch(() => {})
          manifest.cells.push(rec)
          if (actionNote && !/toast visible/.test(actionNote)) {
            routesCheck.skipped[`state:${s.name}`] = `the toast action did not produce a toast on the fixture route (${actionNote}) — the toast state rides the sonnet review loop instead`
          }
          n++
        } catch (err) {
          manifest.cells.push({ id: file, kind: 'state', route: s.name, theme, viewport: vp.w, file: `${file}.png`, error: String(err).slice(0, 200) })
        } finally {
          await spage.close()
        }
      }
    }

    // ── the role cells (admin vs non-admin) ──
    if (wantPhase('role')) {
      const surfaces = [...ROLE_SURFACES(), ...ROLE_ACCOUNT_SURFACES]
      for (const s of surfaces) {
        const file = safeStem(`role-${s.name}-nonadmin-${theme}-${vp.w}`)
        if (doneFiles.has(file)) continue
        const rpage = await ctx.newPage()
        const adminPlane403 = !s.path.startsWith('/preferences')
        try {
          await applyRoleFixture(rpage, adminPlane403, theme)
          await rpage.goto(base + s.path, { waitUntil: 'load', timeout: 30000 })
          await settle(rpage, 1200)
          const m = await rpage.evaluate(MEASURE_JS)
          // THE PIN'S PROOF rides the cell: the resolved scheme on <html>
          // and the theme the store settled on — a dark role cell that
          // rendered light is visible in the manifest, not only in a
          // pixel diff (the wave-6 finding was 14 byte-identical PNGs)
          const themeProof = await rpage
            .evaluate(`({
              dataTheme: document.documentElement.getAttribute('data-theme'),
              storeOwner: localStorage.getItem('testorama.prefs.v1.owner'),
              probeBucketTheme: (() => { try { return JSON.parse(localStorage.getItem('testorama.prefs.v1:user:usr_audit_probe') || '{}').values?.theme ?? null } catch { return 'corrupt' } })(),
            })`)
            // a failed proof is RECORDED, never swallowed as null (the
            // first run of this lane logged 42 nulls and hid the cause)
            .catch((e) => ({ error: String(e).slice(0, 160) }))
          const rec = {
            id: file, kind: 'role', route: s.name, role: 'non-admin(user)', path: s.path,
            theme, viewport: vp.w, fixture: 'role-intercept', file: `${file}.png`,
            fixtureDetail: ROLE_FIXTURE_DETAIL(adminPlane403, theme),
            themeProof,
            measurements: {
              scrollWidth: m.scrollWidth, viewportWidth: vp.w,
              scrollGate: m.scrollWidth <= vp.w ? 'pass' : 'fail',
              minFontPx: m.minFontPx, minFontExample: m.minFontExample,
              smallInteractive: m.smallInteractive,
              pointer: m.pointer,
            },
            triggersSeen: m.triggersSeen ?? [],
          }
          await applyAxe(rec, rpage)
          await rpage.screenshot({ path: join(outDir, rec.file), fullPage: false })
          manifest.cells.push(rec)
          n++
        } catch (err) {
          manifest.cells.push({ id: file, kind: 'role', route: s.name, theme, viewport: vp.w, file: `${file}.png`, error: String(err).slice(0, 200) })
        } finally {
          await rpage.close()
        }
      }
    }

    // ── the scale cells (examples-huge, the named per-route scale) ──
    if (wantPhase('scale') && ent.hugeRun) {
      const HP = (p) => `/spaces/${ent.space}/projects/${ent.hugeProject}${p}`
      const scaleCells = [
        { name: 'testruns-huge', path: HP('/testruns') },
        { name: 'report-huge', path: HP(`/testruns/${ent.hugeRun}/report`) },
        { name: 'cases-huge', path: HP('/testcases') },
        { name: 'defects-huge', path: HP('/defects') },
      ]
      for (const s of scaleCells) {
        const file = safeStem(`scale-${s.name}-${theme}-${vp.w}`)
        if (doneFiles.has(file)) continue
        try {
          await page.goto(base + s.path, { waitUntil: 'load', timeout: 45000 })
          await settle(page, quick ? 1500 : 3500) // the 4000-result feeds
          const m = await page.evaluate(MEASURE_JS)
          const rec = {
            id: file, kind: 'scale', route: s.name, path: s.path, theme, viewport: vp.w,
            fixture: 'seed', file: `${file}.png`,
            measurements: {
              scrollWidth: m.scrollWidth, viewportWidth: vp.w,
              scrollGate: m.scrollWidth <= vp.w ? 'pass' : 'fail',
              minFontPx: m.minFontPx, minFontExample: m.minFontExample,
              smallInteractive: m.smallInteractive,
              pointer: m.pointer,
              axeSkipped: 'scale cell — the 4000-node tree makes axe minutes-slow; contrast rides the base cells',
            },
            triggersSeen: m.triggersSeen ?? [],
          }
          await page.screenshot({ path: join(outDir, rec.file), fullPage: false })
          manifest.cells.push(rec)
          n++
        } catch (err) {
          manifest.cells.push({ id: file, kind: 'scale', route: s.name, theme, viewport: vp.w, file: `${file}.png`, error: String(err).slice(0, 200) })
        }
      }
    }

    // ── the focus-visible cells (390 only; light + dark) ──
    if (wantPhase('focus') && vp.w === 390) {
      const focusRoutes = filteredCells.filter(
        (c) => c.kind === 'base' && ['testruns', 'cases', 'defects', 'dashboards', 'report', 'settings-global-general', 'milestones', 'compare-entry', 'storage', 'login'].includes(c.name),
      )
      for (const cell of focusRoutes) {
        const file = safeStem(`focus-${cell.name}-${theme}-${vp.w}`)
        if (doneFiles.has(file)) continue
        try {
          await page.goto(base + cell.path, { waitUntil: 'load', timeout: 30000 })
          await settle(page, 1200)
          // W2b-11: one Tab only ever reached the skip-to-content link —
          // the rings were never exercised on the surfaces themselves.
          // Tab THROUGH: the skip link stays ring #1 (real evidence of
          // the escape hatch), then three more presses walk into the
          // surface's own controls. The chain of actual focus targets is
          // recorded in the manifest so the PNG is checkable without a
          // pixel guess
          const focusChain = []
          for (let i = 0; i < 4; i++) {
            await page.keyboard.press('Tab')
            await page.waitForTimeout(140)
            const el = await page.evaluate(`(() => {
              const a = document.activeElement
              if (!a || a === document.body || a === document.documentElement) return null
              return {
                tag: a.tagName.toLowerCase(),
                testid: a.dataset?.testid ?? null,
                text: (a.textContent || '').trim().slice(0, 24),
              }
            })()`)
            focusChain.push(el)
          }
          const m = await page.evaluate(MEASURE_JS)
          const rec = {
            id: file, kind: 'focus', route: cell.name, path: cell.path, theme, viewport: vp.w,
            file: `${file}.png`,
            focusChain: focusChain.filter(Boolean),
          // THE CHAIN ASSERTS (the review's fix 3): four dead tabs yield a
          // short chain and no failure — a real chain has 4 entries and its
          // last is NOT the skip link (the only element a single tab reach)
          focusChainOk: focusChain.filter(Boolean).length === 4 && focusChain.filter(Boolean)[3] !== 'skip-to-content',
            measurements: {
              scrollWidth: m.scrollWidth, viewportWidth: vp.w,
              scrollGate: m.scrollWidth <= vp.w ? 'pass' : 'fail',
              minFontPx: m.minFontPx, minFontExample: m.minFontExample,
              smallInteractive: m.smallInteractive,
              pointer: m.pointer,
            },
            triggersSeen: m.triggersSeen ?? [],
          }
          await page.screenshot({ path: join(outDir, rec.file), fullPage: false })
          manifest.cells.push(rec)
          n++
        } catch (err) {
          manifest.cells.push({ id: file, kind: 'focus', route: cell.name, theme, viewport: vp.w, file: `${file}.png`, error: String(err).slice(0, 200) })
        }
      }
    }

    await ctx.close()
  }
}
await browser.close()

// the resume union: prior cells this process never re-visited (their
// route\u2019s entity resolved differently — e.g. boards deleted from the
// shared demo mid-run) stay in the merged manifest, never silently
// dropped
{
  const have = new Set(manifest.cells.map((c) => c.id))
  for (const c of seededCells.values()) {
    if (!have.has(c.id)) manifest.cells.push(c)
  }
}

// ════════════════════════════════════════════════════════════════════
// PART 6 — the checks + FINDINGS.md
// ════════════════════════════════════════════════════════════════════

// triggersSeen keys stay informational (a rendered trigger ≠ an open
// panel — only the open pass's measured panels count as captures).
// Template-literal keys reconcile by prefix at check time below.

const triggerFailures = []
const unkeyedDebt = []
for (const t of inventory) {
  if (TRIGGER_SKIPS[t.key]) continue
  if (CAPTURED_BY_URL[t.key]) {
    noteCapture(t.key, CAPTURED_BY_URL[t.key])
    continue
  }
  const hit = Object.keys(captured).find((k) => keyMatches(t.key, k))
  if (hit) continue
  if (!t.testid && !OPEN_CLICKS[t.key] && !OPEN_KEYS[t.key]) {
    // the unkeyed class: recorded as skip-with-reason AND surfaced as
    // keying debt in FINDINGS (add a data-testid in a fix change)
    unkeyedDebt.push(t)
    continue
  }
  triggerFailures.push({
    key: t.key, component: t.component, file: t.file, line: t.line,
    routes: t.routes, missingOn: missingOn[t.key] ?? ['(no route cell attempted)'],
  })
}

routesCheck.check = routesCheck.failures.length ? 'fail' : 'pass'

const triggerCheck = {
  inventoryCount: inventory.length,
  capturedCount: Object.keys(captured).length,
  skippedCount: Object.keys(TRIGGER_SKIPS).length + unkeyedDebt.length,
  check: triggerFailures.length ? 'fail' : 'pass',
  failures: triggerFailures,
}
manifest.triggers = {
  inventory,
  captured,
  skipped: {
    ...TRIGGER_SKIPS,
    ...Object.fromEntries(
      unkeyedDebt.map((t) => [
        t.key,
        'no data-testid on the trigger — not capturable by key (keying debt, surfaced in FINDINGS; key it in a fix change)',
      ]),
    ),
  },
  runtimeOnly,
  missing: missingOn,
  unkeyedDebt: unkeyedDebt.map((t) => ({ key: t.key, file: t.file, line: t.line })),
  ...triggerCheck,
}
// ── the artifact reconciliation: every PNG in the run dir gets a
// cell record — a resume across code iterations must never leave
// orphaned evidence (records dropped by an older skip path are
// rebuilt minimally from the filename; their measurements live in
// the run that captured them, the screenshots are the evidence) ──
{
  const have = new Set(manifest.cells.map((c) => c.file))
  for (const png of readdirSync(outDir)) {
    if (!png.endsWith('.png') || have.has(png)) continue
    const stem = png.replace(/\.png$/, '')
    const m = /^(\w+)-(.+)-(light|dark)-(\d+)$/.exec(stem)
    if (!m) continue
    manifest.cells.push({
      id: stem, kind: m[1], route: m[2], theme: m[3], viewport: Number(m[4]),
      file: png, note: 'record rebuilt by the artifact reconciliation (captured by an earlier pass of this run)',
    })
  }
}

writeManifest()

// ── FINDINGS.md — the structured skeleton (page, element, law,
//    measurement, screenshot, file:line) ──
const L = []
L.push(`# FINDINGS — frontend audit run ${runId}`)
L.push('')
L.push(`Generated by the sweep (tasks 1-3 infrastructure) from the run's`)
L.push(`measurements. The sonnet review loop (task 3) grows this file with`)
L.push(`gestalt/parity findings against the screenshots; every entry keeps`)
L.push(`the structured format: page, element, law id, measurement,`)
L.push(`screenshot, file:line.`)
L.push('')
L.push(`- base: ${base}`)
L.push(`- cells: ${manifest.cells.length} (${manifest.cells.filter((c) => c.error).length} errored)`)
L.push(`- trigger check: ${triggerCheck.check} (${triggerFailures.length} unaccounted)`)
L.push(`- route check: ${routesCheck.check} (${routesCheck.failures.length} unaccounted)`)
L.push(`- pngs on disk: ${manifest.run.pngsOnDisk ?? countPngsOnDisk()} (recursive — the real artifact count; ${manifest.cells.length} cell records)`)
L.push(`- axe: ${manifest.cells.filter((c) => c.measurements?.axeColorContrast?.violations?.length).length} cell(s) with contrast violations, ${manifest.cells.filter((c) => c.measurements?.axeSkipped).length} axe-skipped (contrast NOT verified — a skip is data, never a clean result)`)
L.push(`- touch emulation: cells captured after the fix record measurements.pointer (coarse at 390, fine at 820/1440); resumed cells predate it`)
L.push('')
L.push('Law citations: every category cites its L1-L20 id(s) explicitly — the')
L.push('canonical registry is web/tests/designLaw/laws.ts; `-adjacent` marks a')
L.push('DESIGN.md prose rule cited together with its nearest law from the §4.3')
L.push('table (openspec add-design-system). The generator self-checks every')
L.push('cited id against the canonical list and fails the run on a drift.')
L.push('')
const section = (title) => {
  L.push(`## ${title}`)
  L.push('')
}
const fmtCell = (c) => `${c.route} (${c.theme}, ${c.viewport}px) — ${c.file}`

// 1. the scroll gate (uniform-overflow rule)
section('Overflow / horizontal scroll (the page never scrolls sideways)')
let any = false
for (const c of manifest.cells) {
  if (c.measurements?.scrollGate === 'fail') {
    any = true
    L.push(`- **page**: ${fmtCell(c)}`)
    L.push(`  - element: documentElement`)
    L.push(`  - law: L11-adjacent + L8 (ids per web/tests/designLaw/laws.ts; the §4.3 table of openspec add-design-system — fixes switch only at 640/1023, never animate layout) · DESIGN.md §Typography&spacing — the shell is a grid of panes; nothing requires pinch zoom`)
    L.push(`  - measurement: scrollWidth ${c.measurements.scrollWidth} > viewport ${c.measurements.viewportWidth}`)
    L.push(`  - file: (runtime — attribute via the review loop)`)
  }
}
if (!any) L.push('(none — every cell passed)')

// 2. the type floor (12px content minimum)
section('Type floor (12px content minimum — 11px licensed auxiliary only inside .tor-type-v1)')
any = false
for (const c of manifest.cells) {
  const fs = c.measurements?.minFontPx
  if (typeof fs === 'number' && fs < 11) {
    any = true
    L.push(`- **page**: ${fmtCell(c)}`)
    L.push(`  - element: ${JSON.stringify(c.measurements.minFontExample)}`)
    L.push(`  - law: L13 (the type ladder — id per web/tests/designLaw/laws.ts; the §4.3 table of openspec add-design-system) · DESIGN.md §Typography — the 12px content floor (--tor-text-min)`)
    L.push(`  - measurement: min computed font-size ${fs}px`)
  }
}
if (!any) L.push('(none below 11px — review the 11px hits for the auxiliary/content split)')

// 3. small interactive boxes at 390 (the 44px coarse-pointer floor)
section('Touch targets at 390 (44px coarse-pointer floor — DESIGN.md §4.2/§5.1)')
any = false
for (const c of manifest.cells) {
  if (c.viewport !== 390) continue
  const small = (c.measurements?.smallInteractive ?? []).filter((s) => s.w < 44 || s.h < 44)
  if (small.length) {
    any = true
    L.push(`- **page**: ${fmtCell(c)} — ${small.length} interactive boxes under 44px`)
    for (const s of small.slice(0, 8)) {
      L.push(`  - element: ${s.tag}${s.testid ? ` [${s.testid}]` : ''} — ${s.w}×${s.h}px`)
    }
    if (small.length > 8) L.push(`  - … +${small.length - 8} more`)
    L.push(`  - law: L14 + L8-adjacent (the §4.2 affordance-floor bundle — ids per web/tests/designLaw/laws.ts; the §4.3 table of openspec add-design-system) · DESIGN.md §4.2/§5.1 — the 44px coarse-pointer floor`)
    L.push(`  - pointer: ${JSON.stringify(c.measurements.pointer ?? '(pre-fix cell — pointer not recorded)')}`)
  }
}
if (!any) L.push('(none — every interactive box at 390 is ≥44px)')

// 4. axe color-contrast (both themes)
section('Color contrast (axe color-contrast, both themes)')
any = false
for (const c of manifest.cells) {
  const v = c.measurements?.axeColorContrast?.violations
  if (v && v.length) {
    any = true
    L.push(`- **page**: ${fmtCell(c)}`)
    for (const viol of v) {
      L.push(`  - element: ${viol.nodes?.[0]?.target?.join(' ') ?? '(see manifest)'} — ${viol.count} node(s)`)
      L.push(`  - law: L7-adjacent (one tone map — id per web/tests/designLaw/laws.ts; the §4.3 table of openspec add-design-system) · WCAG AA via DESIGN.md §Palette & §Accessibility (axe ${viol.id}, ${viol.impact})`)
      L.push(`  - measurement: ${viol.help}`)
    }
  }
}
// the axe skips (finding 3): a timeout/error/missing-axe cell is
// NEVER a clean result — every one is listed with its reason
const axeSkippedCells = manifest.cells.filter((c) => c.measurements?.axeSkipped)
if (axeSkippedCells.length) {
  L.push('')
  L.push(`axe did NOT verify ${axeSkippedCells.length} cell(s) — surfaced, never silently clean:`)
  for (const c of axeSkippedCells) {
    L.push(`- **page**: ${fmtCell(c)}`)
    L.push(`  - reason: ${c.measurements.axeSkipped}`)
  }
}
if (!any && !axeSkippedCells.length) L.push('(none — zero axe color-contrast violations in either theme)')
else if (!any) L.push('(zero violations on the cells axe DID verify — see the skip list above)')

// 5. the dropdown panel width law — TWO grammars since S-C4's fix
//    change (fix-audit-cluster-1): panels WITHOUT a content-sized law
//    regress under 90vw at 390; a CONTENT-SIZED panel (the width-law
//    ruling: min(90vw, max-content) + a floor) regresses by dropping
//    under its floor or overflowing its ceiling instead — the marker
//    class rides the panel's signature
const CONTENT_SIZED_PANELS = [
  { cls: 'tor-switcher-menu', floor: 240 },
  { cls: 'tor-dswitch-menu', floor: 240 },
  { cls: 'tor-ndstart-menu', floor: 240 },
]
section('Dropdown panel width (≥90vw on mobile — or the content-sized floor/ceiling)')
any = false
for (const c of manifest.cells) {
  const r = c.measurements?.panelWidthRatio
  if (typeof r !== 'number' || c.viewport !== 390 || c.kind !== 'open') continue
  const sig = String(c.measurements?.panelSig ?? '')
  const cs = CONTENT_SIZED_PANELS.find((m) => sig.includes(m.cls))
  if (cs) {
    const w = Math.round(r * c.measurements.viewportWidth)
    if (w + 0.5 < cs.floor || r > 0.9 + 0.005) {
      any = true
      L.push(`- **page**: ${fmtCell(c)} — trigger ${c.trigger}`)
      L.push(`  - law: L16-adjacent (one modal/overlay engine — id per web/tests/designLaw/laws.ts; the §4.3 table of openspec add-design-system) · the content-sized panel law (the audit's width-law ruling: min(90vw, max-content) + the ${cs.cls} ${cs.floor}px floor — the fix-candidates' S-C4 grammar)`)
      L.push(`  - measurement: panelWidthRatio ${r} (${Math.round(r * 100)}vw, ${w}px) vs floor ${cs.floor}px / ceiling 90vw — the panel that APPEARED on the click (mask excluded, baseline-diffed)`)
    }
  } else if (r < 0.9) {
    any = true
    L.push(`- **page**: ${fmtCell(c)} — trigger ${c.trigger}`)
    L.push(`  - law: L16-adjacent (one modal/overlay engine — id per web/tests/designLaw/laws.ts; the §4.3 table of openspec add-design-system) · the mobile panel law (fix-mobile-parity: the panel spans ≥90vw at 390)`)
    L.push(`  - measurement: panelWidthRatio ${r} (${Math.round(r * 100)}vw) — the panel that APPEARED on the click (mask excluded, baseline-diffed)`)
  }
}
if (!any) L.push('(none below the laws at 390 — review the open cells for near-misses)')

// 6. the keying debt (unkeyed triggers — the audit's own finding class)
section('Trigger keying debt (no data-testid — not capturable by key)')
any = false
for (const t of unkeyedDebt) {
  any = true
  L.push(`- **element**: ${t.component} — ${t.file.replace(/^web\/src\//, '')}:${t.line}`)
  L.push('  - law: L9-adjacent (inventory completeness, the §4.3 pattern — id per web/tests/designLaw/laws.ts) · the audit\u2019s trigger-inventory contract (keyed by data-testid)')
  L.push(`  - measurement: no data-testid in the source scan${t.routes.length ? ` (routes: ${t.routes.join(', ')})` : ''}`)
}
if (!any) L.push('(none — every trigger is keyed)')

// 7. capture errors (never silent)
section('Capture errors (the sweep itself)')
any = false
for (const c of manifest.cells) {
  if (c.error) {
    any = true
    L.push(`- ${fmtCell(c)} — ${c.error}`)
  }
}
if (!any) L.push('(none)')

L.push('')
L.push('## Review-loop notes (task 3 grows this)')
L.push('')
L.push('- toasts/tooltips/mobile-nav/bottom-bar/empty/error/not-found/loading: see the state/hover/base cells')
L.push('- long-text fixtures: the styleguide sections + the huge dataset names')
L.push('- every fix routes through the pipeline as its own change (never side-fixed)')
L.push('')

// ── the law-id self-check (finding 2): every Lnn cited in FINDINGS
// must be a canonical id from web/tests/designLaw/laws.ts — a
// typo'd or invented citation fails the run loudly ──
const LAW_IDS = Array.from({ length: 20 }, (_, i) => `L${i + 1}`)
for (const mm of L.join('\n').matchAll(/\bL(\d{1,2})\b/g)) {
  if (!LAW_IDS.includes(`L${mm[1]}`)) {
    throw new Error(
      `FINDINGS cites non-canonical law id L${mm[1]} — fix the template (canonical registry: web/tests/designLaw/laws.ts)`,
    )
  }
}

writeFileSync(join(outDir, 'FINDINGS.md'), L.join('\n'))

// the summary + exit
const errored = manifest.cells.filter((c) => c.error).length
const axeSkipTotal = manifest.cells.filter((c) => c.measurements?.axeSkipped).length
console.log(`audit: ${manifest.cells.length} cells captured (${errored} errored) → ${relative(ROOT, outDir)}`)
console.log(`audit: triggers ${triggerCheck.capturedCount}/${triggerCheck.inventoryCount} captured, ${triggerCheck.skippedCount} skipped-with-reason, ${triggerFailures.length} FAILING`)
if (axeSkipTotal) console.log(`audit: axe skipped on ${axeSkipTotal} cell(s) — contrast NOT verified there (see FINDINGS) `)
console.log(`audit: ${countPngsOnDisk()} PNGs on disk (recursive — the real artifact count)`)
if (triggerFailures.length) {
  console.log('audit: UNACCOUNTED TRIGGERS (add a capture or a skip-with-reason):')
  for (const f of triggerFailures.slice(0, 40)) {
    console.log(`  ${f.component} ${f.key} (${f.file.replace(/^web\/src\//, '')}:${f.line}) routes=[${f.routes.join(',')}] missing=${(f.missingOn ?? []).slice(0, 3).join('; ')}`)
  }
  if (triggerFailures.length > 40) console.log(`  … +${triggerFailures.length - 40} more`)
}
if (routesCheck.failures.length) {
  console.log('audit: UNACCOUNTED ROUTES:')
  for (const f of routesCheck.failures) console.log(`  ${f}`)
}
const fail = filter
  ? errored // a filtered run is a TARGETED capture — the whole-inventory
            // coverage checks (triggers, routes) are a full run's job
  : (triggerFailures.length || routesCheck.failures.length || errored)
if (filter) console.log(`audit: check scoped to the filter "${filter}" (the whole-inventory trigger/route checks need an unfiltered run)`)
console.log(`audit: check ${fail ? 'FAIL' : 'PASS'} (${Math.round((Date.now() - t0) / 1000)}s)`)
process.exit(fail ? 1 : 0)
