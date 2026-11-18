#!/usr/bin/env node
/**
 * docs-screenshots.mjs — the docs screenshot pipeline (openspec
 * add-doc-screenshots).
 *
 * Every user-facing guide page carries screenshot pairs (light +
 * dark) of the running product. The captures are GENERATED, never
 * committed: this script shoots the login-free demo (127.0.0.1:8670,
 * `just demo serve` — the same server the review sweep rides) and
 * writes theme-paired PNGs under gitignored docs/assets/screenshots/
 * with STABLE idempotent names; the pages reference those names
 * through generated fragments (docs/_docs-shots/, the changelog/
 * schema pattern) so `just docs build` stays strict-clean even on a
 * fresh clone without captures.
 *
 * Theme law (the sweep's B1A-01 lesson): BOTH localStorage keys are
 * set per context — 'theme' (the parity-capture contract) and
 * 'testorama.theme' (the SPA's own useTheme storage). One key alone
 * silently captures the wrong theme.
 *
 * Demo-data dependence: the captures are only as rich as the demo's
 * seeded content (demo-seed.sh's lanes + milestones, any boards /
 * defects / cases the demo carries, the avantgarde history when
 * present). Entities are DISCOVERED through the public API at run
 * time — nothing is pinned — and a surface without data is skipped
 * (recorded in the manifest); its page then shows the committed
 * placeholder pair until the demo grows the data.
 *
 * Usage:
 *   node scripts/docs-screenshots.mjs [base]   capture + refresh fragments
 *                                           (default base: the demo,
 *                                            http://127.0.0.1:8670)
 *   node scripts/docs-screenshots.mjs --ensure
 *                                           fragments only, no browser:
 *                                           real captures where the PNGs
 *                                           exist, placeholders elsewhere,
 *                                           + the freshness note (runs as
 *                                           a docs-build dependency)
 *
 * Playwright resolves from web/node_modules (the screenshot-sweep
 * import pattern); the capture branch imports it lazily so --ensure
 * never needs a browser or web/node_modules.
 */
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO = join(dirname(fileURLToPath(import.meta.url)), '..')
const OUT_DIR = join(REPO, 'docs', 'assets', 'screenshots')
const FRAG_DIR = join(REPO, 'docs', '_docs-shots')
const PLACEHOLDER_LIGHT = '../assets/img/shot-placeholder-light.svg'
const PLACEHOLDER_DARK = '../assets/img/shot-placeholder-dark.svg'

// ── the shot table: name → stable capture names (<name>-light/-dark.png)
//    and the fragment the pages include. `route` returns null when the
//    demo lacks the entity (the shot is skipped, the placeholder rides).
//    `ready` is the content wait (the surface's own testids where they
//    exist); `clicks` run after load, sweep-style. ──
const SHOTS = [
  {
    name: 'landing',
    alt: 'The projects overview: every project with its latest verdict',
    route: () => '/',
    ready: 'a[href*="/projects/"]',
  },
  {
    name: 'space',
    alt: 'A space: member projects, shared navigation, aggregate health',
    route: (c) => (c.space ? `/spaces/${c.space}` : null),
    ready: '[data-testid="space-landing"], [data-testid="space-members"]',
  },
  {
    name: 'testruns-list',
    alt: 'The test runs list: verdict chips, live badges, group by',
    route: (c) => `${c.demo}/testruns`,
    ready: '[data-testid="runs-view-table"], [data-testid="runs-cards"]',
  },
  {
    name: 'report-summary',
    alt: 'The report: results tree on the left, the run overview on the right',
    route: (c) => (c.run ? `${c.demo}/testruns/${c.run}/report` : null),
    ready: '[data-testid="report-browser"]',
  },
  {
    name: 'report-large',
    alt: 'A real-world report at scale: a 758-test integration run',
    route: (c) => (c.agRun ? `${c.agProjectPath}/testruns/${c.agRun}/report` : null),
    ready: '[data-testid="report-browser"]',
  },
  {
    name: 'milestones',
    alt: 'Milestones: the open sprint and the frozen release with their runs',
    route: (c) => `${c.demo}/milestones`,
    ready: '[data-testid="milestones-view"]',
  },
  {
    name: 'compare-diff',
    alt: 'Run compare in diff mode: the change list and the content diff',
    route: (c) => (c.run && c.runBase ? `${c.demo}/testruns/${c.run}/compare?base=${c.runBase}` : null),
    ready: '[data-testid="compare-body"]',
  },
  {
    name: 'compare-dual',
    alt: 'Side by side mode: both runs as full, case-linked report panes',
    route: (c) => (c.run && c.runBase ? `${c.demo}/testruns/${c.run}/compare?base=${c.runBase}&mode=dual` : null),
    ready: '[data-testid="compare-body"]',
  },
  {
    name: 'cases-list',
    alt: 'The test cases list: status, owner, flake and duration stats',
    route: (c) => `${c.demo}/testcases`,
    ready: '[data-testid="cases-table"]',
  },
  {
    name: 'case-detail',
    alt: 'A test case: cross-run history with statuses and durations',
    route: (c) => (c.case ? `${c.demo}/testcases/${c.case}` : null),
    ready: '[data-testid="case-history"]',
  },
  {
    name: 'defects-registry',
    alt: 'The defect registry: triage suggestions and known defects',
    route: (c) => `${c.demo}/defects`,
    ready: '[data-testid="defect-list"]',
  },
  {
    name: 'defect-detail',
    alt: 'A defect: the visible signature, occurrences, and tracker links',
    route: (c) => (c.defect ? `${c.demo}/defects/${c.defect}` : null),
    ready: '[data-testid="defect-right"], [data-testid="defect-detail-scroll"]',
  },
  {
    name: 'dashboard-board',
    alt: 'A dashboard: trend charts and KPI tiles over the project\'s runs',
    route: (c) => (c.board ? `${c.demo}/dashboards/${c.board}` : null),
    ready: '[data-testid="board-filter-bar"], canvas',
  },
  {
    name: 'board-edit',
    alt: 'The dashboard builder: drag handles, resize grips, the config pane',
    route: (c) => (c.board ? `${c.demo}/dashboards/${c.board}/edit` : null),
    ready: '[data-testid="board-menu"]',
  },
  {
    name: 'settings-general',
    alt: 'Project settings: the scope picker and the topic list',
    route: () => `/settings?project=demo`,
    ready: '[data-testid="settings-nav-general"]',
  },
  {
    name: 'settings-spaces',
    alt: 'Space management under global settings',
    route: () => `/settings?scope=global&section=spaces`,
    ready: '[data-testid="settings-nav-spaces"]',
  },
  {
    name: 'settings-requirements',
    alt: 'Requirement sources: the label and link seams that claim coverage',
    route: () => `/settings?project=demo&section=requirements`,
    ready: '[data-testid="settings-nav-requirements"]',
  },
  {
    name: 'settings-notifications',
    alt: 'Notification channels: wiring email and webhook delivery',
    route: () => `/settings?project=demo&section=notifications`,
    ready: '[data-testid="settings-nav-notifications"]',
  },
]

const THEMES = ['light', 'dark']
const VIEWPORT = { width: 1440, height: 900 }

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
  const ctx = { demo: '/spaces/testing/projects/demo', space: null, run: null, runBase: null, case: null, defect: null, board: null, agRun: null, agProjectPath: null }

  // the demo space: 'testing' when present, else the first space
  const spaces = await api(base, '/api/v1/admin/spaces')
  if (Array.isArray(spaces) && spaces.length > 0) {
    const slug = spaces.find((s) => (s.slug ?? s.name) === 'testing')?.slug ?? spaces[0].slug ?? spaces[0].name
    if (slug) ctx.space = slug
  }

  // the demo project path under the discovered space (falls back to the
  // canonical testing form the sweep rides when spaces are absent)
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
    ctx.runBase = older[0]?.id ?? null
  }

  // a case with the deepest history (prefer one currently failing)
  const cases = (await api(base, '/api/v1/projects/demo/testcases?limit=50')) ?? []
  ctx.case =
    [...cases].sort((a, b) => (b.runs ?? 0) - (a.runs ?? 0) || (a.currentStatus === 'failed' ? -1 : 1))[0]?.id ?? null

  // the defect with the most occurrences
  const defects = (await api(base, '/api/v1/projects/demo/defects?limit=50')) ?? []
  ctx.defect = [...defects].sort((a, b) => (b.occurrences ?? 0) - (a.occurrences ?? 0))[0]?.id ?? null

  // a curated board: Trends first (the demo's chart-rich template), any
  // populated board otherwise
  const boards = (await api(base, '/api/v1/projects/demo/dashboards')) ?? []
  ctx.board =
    (boards.find((b) => b.name === 'Trends' && (b.doc?.widgets?.length ?? 1) > 0) ??
      boards.find((b) => (b.doc?.widgets?.length ?? 0) > 0) ??
      boards[0])?.id ?? null

  // the avantgarde history when the demo carries it: the biggest run
  const AG = 'avantgarde-system-integration-test'
  const agRuns = (await api(base, `/api/v1/projects/${AG}/testruns?limit=20`)) ?? []
  const agRun = [...agRuns].sort((a, b) => (b.counters?.total ?? 0) - (a.counters?.total ?? 0))[0]
  if (agRun && (agRun.counters?.total ?? 0) >= 100) {
    ctx.agRun = agRun.id
    ctx.agProjectPath = ctx.space ? `/spaces/${ctx.space}/projects/${AG}` : `/projects/${AG}`
  }

  return ctx
}

function git(args) {
  try {
    return execFileSync('git', args, { cwd: REPO, encoding: 'utf8' }).trim()
  } catch {
    return null
  }
}

// ── capture: both themes, stable names, the sweep's settling rules ──
async function capture(base) {
  const { chromium } = await import('../web/node_modules/@playwright/test/index.mjs')
  const ctx = await discover(base)
  console.log(
    `docs-shots: demo state — space=${ctx.space ?? 'none'} run=${ctx.run ?? 'none'} (base ${ctx.runBase ?? 'none'})` +
      ` case=${ctx.case ?? 'none'} defect=${ctx.defect ?? 'none'} board=${ctx.board ?? 'none'} ag=${ctx.agRun ?? 'none'}`,
  )

  mkdirSync(OUT_DIR, { recursive: true })
  const manifest = {
    capturedAt: new Date().toISOString(),
    commit: git(['rev-parse', 'HEAD']) ?? 'unknown',
    base,
    shots: [],
  }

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
    for (const shot of SHOTS) {
      const path = shot.route(ctx)
      const file = `${shot.name}-${theme}.png`
      const entry = { name: shot.name, theme, file, path }
      if (!path) {
        entry.status = 'skipped'
        entry.reason = 'demo lacks the entity for this shot'
        manifest.shots.push(entry)
        console.log(`docs-shots: ${file} SKIPPED (${entry.reason})`)
        continue
      }
      try {
        await page.goto(base + path, { waitUntil: 'load', timeout: 30000 })
        if (shot.ready) {
          await page.waitForSelector(shot.ready, { state: 'visible', timeout: 10000 })
        }
        await page.evaluate(() => document.fonts.ready)
        await page.waitForTimeout(1600) // charts + SSE settle (networkidle never fires with SSE)
        for (const tid of shot.clicks ?? []) {
          await page.click(`[data-testid="${tid}"]`, { timeout: 5000 })
          await page.waitForTimeout(700)
        }
        // scroll-safe by construction (no fullPage): recorded anyway
        entry.scrollWidth = await page.evaluate(() => document.documentElement.scrollWidth)
        await page.screenshot({ path: join(OUT_DIR, file), fullPage: false })
        entry.status = 'captured'
        manifest.shots.push(entry)
        console.log(`docs-shots: ${file} (scrollWidth ${entry.scrollWidth})`)
      } catch (err) {
        entry.status = 'error'
        entry.error = String(err).slice(0, 200)
        manifest.shots.push(entry)
        console.log(`docs-shots: ${file} FAILED: ${entry.error}`)
      }
    }
    await bc.close()
  }
  await browser.close()
  writeFileSync(join(OUT_DIR, 'manifest.json'), JSON.stringify(manifest, null, 2))
  const ok = manifest.shots.filter((s) => s.status === 'captured').length
  console.log(`docs-shots: ${ok}/${SHOTS.length * THEMES.length} captures → ${join(OUT_DIR, 'manifest.json')}`)
}

// ── ensure: fragments + freshness, text only, no browser ──
function readManifest() {
  try {
    return JSON.parse(readFileSync(join(OUT_DIR, 'manifest.json'), 'utf8'))
  } catch {
    return null
  }
}

function ensure() {
  mkdirSync(FRAG_DIR, { recursive: true })
  const manifest = readManifest()
  let real = 0
  for (const shot of SHOTS) {
    const light = join(OUT_DIR, `${shot.name}-light.png`)
    const dark = join(OUT_DIR, `${shot.name}-dark.png`)
    const haveReal = existsSync(light) && existsSync(dark)
    if (haveReal) real++
    const src = (theme) =>
      haveReal ? `../assets/screenshots/${shot.name}-${theme}.png` : theme === 'light' ? PLACEHOLDER_LIGHT : PLACEHOLDER_DARK
    const provenance = manifest?.shots?.find((s) => s.name === shot.name && s.status !== 'captured')
      ? ` (${manifest.shots.find((s) => s.name === shot.name).status})`
      : ''
    writeFileSync(
      join(FRAG_DIR, `${shot.name}.md`),
      `<!-- GENERATED by scripts/docs-screenshots.mjs (just docs screenshots) — do not edit;\n     stable names: docs/assets/screenshots/${shot.name}-{light,dark}.png${provenance} -->\n` +
        `![${shot.alt}](${src('light')}#only-light){loading=lazy}\n` +
        `![${shot.alt}](${src('dark')}#only-dark){loading=lazy}\n`,
    )
  }

  // the freshness note: the captures are older than the code → say so
  const codeDate = git(['log', '-1', '--format=%cI', '--', 'web/src']) ?? new Date().toISOString()
  let note
  if (!manifest) {
    note =
      `<small class="shot-freshness">Screenshots on these pages are generated from a live demo — ` +
      `this build has none yet. Run \`just docs screenshots\`, then \`just docs\`.</small>`
  } else {
    const when = manifest.capturedAt.slice(0, 10)
    const sha = (manifest.commit ?? '').slice(0, 7)
    // parse to epoch: git %cI carries a local offset (…+01:00) and the
  // manifest is UTC — a lexicographic compare reads the offset as a
  // UTC hour and mis-marks stale by the offset window
  const stale = new Date(manifest.capturedAt).getTime() < new Date(codeDate).getTime()
    note = stale
      ? `<small class="shot-freshness shot-freshness--stale">Screenshots: captured ${when} (${sha || 'unknown'}), ` +
        `older than the latest web changes — rerun \`just docs screenshots\`.</small>`
      : `<small class="shot-freshness">Screenshots: captured ${when} from the demo build (${sha || 'unknown'}) — ` +
        `regenerate with \`just docs screenshots\`.</small>`
  }
  writeFileSync(join(FRAG_DIR, '_freshness.md'), `<!-- GENERATED — the capture freshness note -->\n${note}\n`)
  console.log(`docs-shots: fragments written → ${FRAG_DIR} (${real}/${SHOTS.length} real captures, rest placeholders)`)
}

const arg = process.argv[2] ?? ''
if (arg === '--ensure') {
  ensure()
} else {
  const base = arg || process.env.DOCS_SHOT_BASE || 'http://127.0.0.1:8670'
  await capture(base)
  ensure()
}
